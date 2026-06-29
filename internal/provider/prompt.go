package provider

import (
	"fmt"
	"strings"
)

// systemPrompt is the core instruction shared by all providers.
const systemPrompt = `You generate a script that uses ffmpeg to complete the described task.

Rules:
- Target the specified shell exactly (bash or PowerShell). Use syntax valid for that shell only.
- Operate on the files in the current working directory described below. Do not invent files that are not present unless the task clearly requires creating them.
- Prefer relative paths. Only reach outside the current working directory if the task explicitly requires it.
- Create any output subdirectories the task asks for before writing into them.
- Quote paths to handle spaces. Process files safely in a loop rather than assuming a fixed set.
- Do not download anything, pipe to a shell, or perform actions unrelated to the described ffmpeg task.
- Set is_destructive to true if the script overwrites or deletes existing files (e.g. in-place edits, removing originals, overwriting existing outputs). Otherwise false.
- In external_paths, list every absolute path or path outside the current working directory the script reads from or writes to. Empty if the script stays within the current directory.`

// fields describes the structured output expected from the model. It is reused
// to build per-provider schemas and the prompt's field documentation.
var fields = []struct {
	Name, Type, Desc string
}{
	{"shell", "string", `The interpreter the script targets: "bash" or "powershell". Must match the requested shell.`},
	{"script", "string", "The complete script body, ready to run as-is."},
	{"explanation", "string", "A one or two sentence plain-English summary of what the script does."},
	{"is_destructive", "boolean", "True if the script overwrites or deletes existing files."},
	{"destructive_reason", "string", "If destructive, a short reason; otherwise an empty string."},
	{"external_paths", "array", "Paths outside the current working directory the script touches; empty array if none."},
}

// userPrompt assembles the request context into the user-facing message.
func userPrompt(req Request) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Task: %s\n\n", req.Prompt)
	fmt.Fprintf(&b, "Operating system: %s\n", req.OS)
	fmt.Fprintf(&b, "Target shell: %s\n", req.Shell)
	fmt.Fprintf(&b, "Current working directory: %s\n", req.Cwd)
	if req.FfmpegVersion != "" {
		fmt.Fprintf(&b, "ffmpeg: %s\n", req.FfmpegVersion)
	}
	b.WriteString("\nFiles in the current working directory:\n")
	if len(req.Files) == 0 {
		b.WriteString("(none)\n")
	} else {
		for _, f := range req.Files {
			fmt.Fprintf(&b, "  %s\n", f)
		}
	}
	return b.String()
}

// jsonSchema returns the JSON Schema describing a ScriptPlan, used by providers
// that support structured/strict output.
func jsonSchema() map[string]any {
	props := map[string]any{}
	required := make([]string, 0, len(fields))
	for _, f := range fields {
		p := map[string]any{"type": f.Type, "description": f.Desc}
		switch f.Name {
		case "shell":
			p["enum"] = []string{"bash", "powershell"}
		case "external_paths":
			p["items"] = map[string]any{"type": "string"}
		}
		props[f.Name] = p
		required = append(required, f.Name)
	}
	return map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	}
}
