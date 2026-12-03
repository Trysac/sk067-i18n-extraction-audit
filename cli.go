package i18nextractionaudit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const usageText = `usage:
  i18n-audit scan <path> [--format json|md]
  i18n-audit catalog <dir> --base <lang> [--src <path>] [--format json|md]

exit codes: 0 no findings, 1 findings, 2 usage or input error
`

type options struct {
	cmd    string
	path   string
	format string
	base   string
	src    string
}

func parseArgs(args []string) (options, error) {
	o := options{format: "json"}
	if len(args) == 0 {
		return o, newErr(CodeUsage, "missing command")
	}
	o.cmd = args[0]
	if o.cmd != "scan" && o.cmd != "catalog" {
		return o, newErr(CodeUsage, "unknown command %s", o.cmd)
	}
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		name, val, hasVal := strings.Cut(a, "=")
		if !strings.HasPrefix(a, "--") {
			if o.path != "" {
				return o, newErr(CodeUsage, "unexpected argument %s", a)
			}
			o.path = a
			continue
		}
		if name != "--format" && name != "--base" && name != "--src" {
			return o, newErr(CodeUsage, "unknown flag %s", name)
		}
		if !hasVal {
			i++
			if i >= len(rest) {
				return o, newErr(CodeUsage, "missing value for %s", name)
			}
			val = rest[i]
		}
		switch name {
		case "--format":
			o.format = val
		case "--base":
			o.base = val
		default:
			o.src = val
		}
	}
	if o.format != "json" && o.format != "md" {
		return o, newErr(CodeUsage, "format must be json or md")
	}
	if o.path == "" {
		return o, newErr(CodeUsage, "missing path")
	}
	if o.cmd == "scan" && (o.base != "" || o.src != "") {
		return o, newErr(CodeUsage, "--base and --src belong to catalog")
	}
	if o.cmd == "catalog" && o.base == "" {
		return o, newErr(CodeUsage, "catalog needs --base")
	}
	return o, nil
}

func execute(args []string) (Report, string, error) {
	o, err := parseArgs(args)
	if err != nil {
		return Report{}, "", err
	}
	var rep Report
	if o.cmd == "scan" {
		rep, err = Scan(o.path)
	} else {
		rep, err = Catalog(o.path, o.base, o.src)
	}
	return rep, o.format, err
}

// Run executes the i18n-audit command line and returns the process exit code:
// 0 without findings, 1 with findings, 2 on a usage or input error.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	rep, format, err := execute(args)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		var ae *Error
		if errors.As(err, &ae) && ae.Code == CodeUsage {
			fmt.Fprint(stderr, usageText)
		}
		return 2
	}
	if format == "md" {
		fmt.Fprint(stdout, renderMarkdown(rep))
	} else {
		data, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			fmt.Fprintln(stderr, "cannot encode report")
			return 2
		}
		fmt.Fprintln(stdout, string(data))
	}
	if len(rep.Findings) > 0 {
		return 1
	}
	return 0
}

var cellEscaper = strings.NewReplacer("|", "\\|", "\n", " ", "`", "'")

func location(f Finding) string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d", f.File, f.Line)
	}
	if f.Key != "" {
		return fmt.Sprintf("%s (%s)", f.File, f.Key)
	}
	return f.File
}

func renderMarkdown(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# i18n audit: %s\n\nFindings: %d\n", r.Command, len(r.Findings))
	if len(r.Findings) > 0 {
		b.WriteString("\n| Rule | Severity | Location | Message |\n|---|---|---|---|\n")
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", f.Rule, f.Severity, cellEscaper.Replace(location(f)), cellEscaper.Replace(f.Message))
		}
	}
	if len(r.Coverage) > 0 {
		b.WriteString("\n## Coverage\n\n| Language | Translated | Total | Missing | Coverage |\n|---|---|---|---|---|\n")
		for _, c := range r.Coverage {
			fmt.Fprintf(&b, "| %s | %d | %d | %d | %d%% |\n", cellEscaper.Replace(c.Language), c.Translated, c.Total, c.Missing, c.Percent)
		}
	}
	return b.String()
}
