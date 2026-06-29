# ffmpai

Describe an ffmpeg task in plain language. `ffmpai` asks a preconfigured LLM to
generate a shell script for it, shows you the script, checks it for risky
operations, and runs it.

```
ffmpai convert all the mp4 files in this folder into mp3, \
  putting them into a subfolder called 'mp3' with the same filenames
```

Cross-platform (macOS, Linux, Windows). Generates **bash** on macOS/Linux and
**PowerShell** on Windows.

## Installation

`ffmpai` is a single self-contained binary. You also need
[ffmpeg](https://ffmpeg.org) installed and on your PATH.

Download the binary for your platform from the
[releases page](https://github.com/lachlansleight/ffmpai/releases), then:

### macOS (Apple Silicon)

```sh
chmod +x ffmpai-darwin-arm64
xattr -d com.apple.quarantine ffmpai-darwin-arm64   # clears the Gatekeeper warning
sudo mv ffmpai-darwin-arm64 /usr/local/bin/ffmpai
```

Install ffmpeg with `brew install ffmpeg` if you don't have it.

### Linux (x86_64)

```sh
chmod +x ffmpai-linux-amd64
sudo mv ffmpai-linux-amd64 /usr/local/bin/ffmpai
```

Install ffmpeg with your package manager (e.g. `sudo apt install ffmpeg`).

### Windows

1. Download `ffmpai-windows-amd64.exe` and rename it to `ffmpai.exe`.
2. Move it to a folder on your `PATH` (e.g. `C:\Users\<you>\bin`), or add its
   folder to `PATH` via *Settings → Environment Variables*.
3. Open PowerShell or Command Prompt and run `ffmpai`.

Install ffmpeg from [ffmpeg.org](https://ffmpeg.org/download.html) and make sure
`ffmpeg.exe` is on your `PATH`.

## Build from source

Requires [Go](https://go.dev) 1.23+ and [ffmpeg](https://ffmpeg.org) on your PATH.

Build for your own machine:

```sh
go build -o ffmpai ./cmd/ffmpai
# then move ./ffmpai somewhere on your PATH
```

Build the release binaries for all supported platforms (macOS Apple Silicon,
Linux x86_64, Windows x86_64) into `./dist`:

```sh
./build.sh
```

## Setup

```sh
ffmpai setup
```

Pick a provider (Anthropic Claude Opus 4.8, OpenAI GPT-5.5, or Google Gemini 3.1
Pro) and paste its API key. The key is stored in your OS keychain (macOS
Keychain, Windows Credential Manager, libsecret on Linux). You can override it at
any time with an environment variable: `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, or
`GEMINI_API_KEY`.

## Usage

```sh
ffmpai <describe what you want>
```

What happens:

1. **Context.** Your OS, target shell, working directory, file list, and ffmpeg
   version are sent to the model along with your request.
2. **Generation.** The model returns a structured result: the script, a plain
   summary, a destructive flag, and any paths it believes are touched outside the
   current directory.
3. **Preview.** The script is **always** shown before anything runs.
4. **Safety scan.** A local scan independently checks for absolute paths,
   `..` traversal, home-directory references, deletes/overwrites, `sudo`, and
   pipes into a shell.
5. **Confirmation.**
   - Normal scripts: a simple `y/N` prompt (skippable with `--yes`).
   - Destructive scripts, or anything that reaches outside the current
     directory: you must type `yes` explicitly. `--yes` does **not** bypass this.

### Flags

| Flag        | Effect                                                       |
| ----------- | ----------------------------------------------------------- |
| `--dry-run` | Generate and show the script, but never run it.             |
| `-y, --yes` | Skip the confirmation for non-destructive, in-directory scripts. |

## Safety notes

The out-of-directory and destructive checks are **heuristics**, not a sandbox. A
generated script can still do something unexpected. The previewed script is the
real safety control — read it before confirming.

## Layout

```
cmd/ffmpai          entry point
internal/cli        cobra commands, prompts, the run flow
internal/config     non-secret settings (provider, model)
internal/secrets    API keys via the OS keychain
internal/provider   LLM abstraction + Anthropic / OpenAI / Gemini
internal/safety     local static scan of generated scripts
internal/runner     environment detection + script execution
```
