// Package runner inspects the local environment and executes a generated script
// using the appropriate shell.
package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// maxFiles caps how many directory entries are sent to the model as context.
const maxFiles = 300

// Shell returns the script interpreter for the current OS: "powershell" on
// Windows, "bash" elsewhere.
func Shell() string {
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "bash"
}

// FfmpegVersion returns a short ffmpeg version string, or "" if ffmpeg is not on
// PATH.
func FfmpegVersion() string {
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		return ""
	}
	out, err := exec.Command(path, "-version").Output()
	if err != nil {
		return path
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line)
}

// HasFfmpeg reports whether ffmpeg is available on PATH.
func HasFfmpeg() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

// ListFiles returns the names of entries in dir (directories suffixed with "/"),
// capped at maxFiles.
func ListFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > maxFiles {
		names = names[:maxFiles]
	}
	return names, nil
}

// Run writes the script to a temp file and executes it with the matching shell,
// streaming stdout/stderr. The working directory is dir.
func Run(shell, script, dir string) error {
	var ext string
	if shell == "powershell" {
		ext = ".ps1"
	} else {
		ext = ".sh"
	}

	f, err := os.CreateTemp("", "ffmpai-*"+ext)
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)

	if _, err := f.WriteString(script); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o700); err != nil {
		return err
	}

	var cmd *exec.Cmd
	switch shell {
	case "powershell":
		ps := "powershell"
		if _, err := exec.LookPath("pwsh"); err == nil {
			ps = "pwsh"
		}
		cmd = exec.Command(ps, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", tmp)
	default:
		cmd = exec.Command("bash", tmp)
	}
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("script exited with error: %w", err)
	}
	return nil
}

// ScriptExt returns the file extension a script for the given shell would use.
func ScriptExt(shell string) string {
	if shell == "powershell" {
		return ".ps1"
	}
	return ".sh"
}

// Abs returns the absolute form of p relative to dir, for display.
func Abs(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}
