// Package safety performs a local, heuristic scan of a generated script to catch
// signals the model may have under-reported: filesystem reach outside the
// current working directory and other dangerous operations. It is a backstop,
// not a sandbox — the human reviewing the previewed script is the real control.
package safety

import (
	"bufio"
	"regexp"
	"strings"
)

// Finding is a single flagged line in the script.
type Finding struct {
	Line int    // 1-based line number
	Text string // the offending line, trimmed
	Why  string // why it was flagged
}

// Report is the result of scanning a script.
type Report struct {
	// OutsideCwd is true if the scan found references that may reach outside the
	// current working directory.
	OutsideCwd bool
	// Findings holds every flagged line.
	Findings []Finding
}

var (
	reAbsUnix  = regexp.MustCompile(`(^|[\s"'=(])/[^\s"')]+`)
	reHome     = regexp.MustCompile(`(^|[\s"'=(])~[/\s"']`)
	reHomeVar  = regexp.MustCompile(`\$HOME|\$\{HOME\}|%USERPROFILE%|\$env:USERPROFILE`)
	reParent   = regexp.MustCompile(`\.\.[\\/]`)
	reAbsWin   = regexp.MustCompile(`[A-Za-z]:[\\/]`)
	rePipeSh   = regexp.MustCompile(`\|\s*(sudo\s+)?(ba)?sh\b`)
	reDownload = regexp.MustCompile(`\b(curl|wget|iwr|Invoke-WebRequest|Invoke-Expression|iex)\b`)
	reDelete   = regexp.MustCompile(`\b(rm|rmdir|del|Remove-Item|unlink|shred|dd)\b`)
	reSudo     = regexp.MustCompile(`\bsudo\b`)
)

// reachRules flag filesystem references that may escape the working directory.
var reachRules = []struct {
	re  *regexp.Regexp
	why string
}{
	{reAbsUnix, "absolute path"},
	{reAbsWin, "absolute Windows path"},
	{reHome, "home directory reference (~)"},
	{reHomeVar, "home directory environment variable"},
	{reParent, "parent-directory traversal (..)"},
}

// dangerRules flag operations that warrant extra scrutiny regardless of path.
var dangerRules = []struct {
	re  *regexp.Regexp
	why string
}{
	{rePipeSh, "pipes into a shell"},
	{reDownload, "network download or dynamic execution"},
	{reDelete, "deletes or overwrites files"},
	{reSudo, "runs with elevated privileges"},
}

// Scan inspects a script line by line and returns a Report.
func Scan(script string) Report {
	var report Report
	sc := bufio.NewScanner(strings.NewReader(script))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for sc.Scan() {
		line++
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, r := range reachRules {
			if r.re.MatchString(raw) {
				report.OutsideCwd = true
				report.Findings = append(report.Findings, Finding{Line: line, Text: trimmed, Why: r.why})
			}
		}
		for _, r := range dangerRules {
			if r.re.MatchString(raw) {
				report.Findings = append(report.Findings, Finding{Line: line, Text: trimmed, Why: r.why})
			}
		}
	}
	return report
}
