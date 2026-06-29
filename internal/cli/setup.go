package cli

import (
	"fmt"
	"strconv"

	"github.com/liquidcity/ffmpai/internal/config"
	"github.com/liquidcity/ffmpai/internal/provider"
	"github.com/liquidcity/ffmpai/internal/secrets"
	"github.com/spf13/cobra"
)

func newSetupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Choose an LLM provider and store its API key",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSetup()
		},
	}
}

func runSetup() error {
	fmt.Println(bold + "ffmpai setup" + reset)
	fmt.Println("Select the LLM provider to use:")
	for i, id := range provider.IDs {
		fmt.Printf("  %d) %s\n", i+1, provider.DisplayName[id])
	}

	var chosen string
	for {
		sel, err := readLine(fmt.Sprintf("Enter a number [1-%d]: ", len(provider.IDs)))
		if err != nil {
			return err
		}
		n, err := strconv.Atoi(sel)
		if err == nil && n >= 1 && n <= len(provider.IDs) {
			chosen = provider.IDs[n-1]
			break
		}
		fmt.Println(red + "Please enter a valid number." + reset)
	}

	model := provider.DefaultModel[chosen]
	custom, err := readLine(fmt.Sprintf("Model [%s]: ", model))
	if err != nil {
		return err
	}
	if custom != "" {
		model = custom
	}

	key, err := readSecret(fmt.Sprintf("Enter your %s API key: ", provider.DisplayName[chosen]))
	if err != nil {
		return err
	}
	if key == "" {
		return fmt.Errorf("no API key entered")
	}

	if err := secrets.Set(chosen, key); err != nil {
		return fmt.Errorf("could not store API key in the keychain: %w\nYou can instead set the %s environment variable", err, secrets.EnvVar(chosen))
	}
	if err := config.Save(&config.Config{Provider: chosen, Model: model}); err != nil {
		return err
	}

	fmt.Printf(green+"Done."+reset+" Using %s (%s). Key stored in the OS keychain.\n", provider.DisplayName[chosen], model)
	return nil
}
