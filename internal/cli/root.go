package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/liquidcity/ffmpai/internal/config"
	"github.com/liquidcity/ffmpai/internal/provider"
	"github.com/liquidcity/ffmpai/internal/runner"
	"github.com/liquidcity/ffmpai/internal/safety"
	"github.com/liquidcity/ffmpai/internal/secrets"
	"github.com/spf13/cobra"
)

var (
	flagYes    bool
	flagDryRun bool
)

// Execute runs the root command.
func Execute() error {
	root := &cobra.Command{
		Use:   "ffmpai [request...]",
		Short: "Describe an ffmpeg task in plain language; ffmpai writes and runs the script",
		Long: "ffmpai turns a natural-language request into an ffmpeg script using a\n" +
			"preconfigured LLM, shows it to you, checks it for risky operations, and runs it.\n\n" +
			"Example:\n" +
			"  ffmpai convert all the mp4 files in this folder into mp3 in a subfolder called mp3",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return run(cmd.Context(), strings.Join(args, " "))
		},
	}

	root.Flags().BoolVarP(&flagYes, "yes", "y", false, "skip the run confirmation for non-destructive scripts")
	root.Flags().BoolVar(&flagDryRun, "dry-run", false, "generate and show the script but never run it")
	root.AddCommand(newSetupCmd())

	return root.Execute()
}

func run(ctx context.Context, request string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, config.ErrNotConfigured) {
			fmt.Println(yellow + "ffmpai isn't set up yet." + reset + " Run " + bold + "ffmpai setup" + reset + " to choose a provider and enter an API key.")
			return nil
		}
		return err
	}

	apiKey, err := secrets.Get(cfg.Provider)
	if err != nil {
		return err
	}

	prov, err := provider.New(cfg.Provider, apiKey, cfg.Model)
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	if !runner.HasFfmpeg() {
		fmt.Println(yellow + "Warning: ffmpeg was not found on your PATH." + reset + " The generated script will fail without it.")
		if !confirm("Continue anyway?") {
			return nil
		}
	}

	files, err := runner.ListFiles(cwd)
	if err != nil {
		return err
	}

	req := provider.Request{
		Prompt:        request,
		OS:            runtime.GOOS,
		Shell:         runner.Shell(),
		Cwd:           cwd,
		Files:         files,
		FfmpegVersion: runner.FfmpegVersion(),
	}

	fmt.Printf(dim+"Asking %s…"+reset+"\n", provider.DisplayName[cfg.Provider])
	plan, err := prov.Generate(ctx, req)
	if err != nil {
		return err
	}

	shell := plan.Shell
	if shell != "bash" && shell != "powershell" {
		shell = req.Shell // fall back to the local default
	}

	printPlan(plan, shell)

	report := safety.Scan(plan.Script)
	outsideCwd := report.OutsideCwd || len(plan.ExternalPaths) > 0
	printSafety(plan, report)

	if flagDryRun {
		fmt.Println(dim + "(dry run — not executing)" + reset)
		return nil
	}

	// Always require a confirmation. Destructive or outside-cwd operations
	// require an explicit, typed confirmation regardless of --yes.
	needsExplicit := plan.IsDestructive || outsideCwd
	if needsExplicit {
		fmt.Println()
		if plan.IsDestructive {
			fmt.Println(red + bold + "This operation is destructive." + reset + " " + plan.DestructiveReason)
		}
		if outsideCwd {
			fmt.Println(red + bold + "This script may affect files outside the current directory." + reset)
		}
		ans, _ := readLine("Type " + bold + "yes" + reset + " to run it: ")
		if strings.ToLower(strings.TrimSpace(ans)) != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	} else if !flagYes {
		if !confirm("Run this script?") {
			fmt.Println("Aborted.")
			return nil
		}
	}

	fmt.Println(dim + "Running…" + reset)
	if err := runner.Run(shell, plan.Script, cwd); err != nil {
		return err
	}
	fmt.Println(green + "Done." + reset)
	return nil
}

func printPlan(plan *provider.ScriptPlan, shell string) {
	fmt.Println()
	if plan.Explanation != "" {
		fmt.Println(bold + plan.Explanation + reset)
	}
	fmt.Printf(dim+"shell: %s"+reset+"\n", shell)
	fmt.Println(dim + "────────────────────────────────────────" + reset)
	fmt.Println(cyan + plan.Script + reset)
	fmt.Println(dim + "────────────────────────────────────────" + reset)
}

func printSafety(plan *provider.ScriptPlan, report safety.Report) {
	if len(plan.ExternalPaths) > 0 {
		fmt.Println(yellow + "Model-reported paths outside this directory:" + reset)
		for _, p := range plan.ExternalPaths {
			fmt.Printf("  %s\n", p)
		}
	}
	if len(report.Findings) > 0 {
		fmt.Println(yellow + "Safety scan flagged:" + reset)
		for _, f := range report.Findings {
			fmt.Printf("  line %d (%s): %s\n", f.Line, f.Why, f.Text)
		}
	}
}
