package i18nextractionaudit_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	audit "github.com/Trysac/sk067-i18n-extraction-audit"
)

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := audit.Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunScanExitCodes(t *testing.T) {
	clean := t.TempDir()
	write(t, clean, "a.tsx", "const a = <b>{t(\"x\")}</b>;\n")
	if code, out, _ := run("scan", clean); code != 0 || !strings.Contains(out, `"findings": []`) {
		t.Fatalf("clean: code %d out %q", code, out)
	}
	dirty := t.TempDir()
	write(t, dirty, "index.html", "<button>Save</button>\n")
	// --format json is the default and --format md renders a table.
	code, out, _ := run("scan", dirty, "--format", "json")
	if code != 1 {
		t.Fatalf("dirty json: code %d", code)
	}
	var rep audit.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Findings) != 1 || rep.Findings[0].Rule != "R01" {
		t.Fatalf("bad json output %q: %v", out, err)
	}
	code, out, _ = run("scan", dirty, "--format", "md")
	if code != 1 || !strings.Contains(out, "| R01 | warning | index.html:1 |") || !strings.HasPrefix(out, "# i18n audit: scan\n\nFindings: 1\n") {
		t.Fatalf("dirty md: code %d out %q", code, out)
	}
	if code, _, _ := run("scan", dirty, "--format=md"); code != 1 {
		t.Fatalf("--format=md: code %d", code)
	}
}

func TestRunCatalog(t *testing.T) {
	dir := catalogFixture(t)
	code, out, _ := run("catalog", dir, "--base", "en", "--format", "md")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	for _, want := range []string{"| R06 | error | es.json (only) |", "expected [name], found [nombre]", "## Coverage", "| es | 2 | 4 | 2 | 50% |"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	clean := t.TempDir()
	write(t, clean, "en.json", `{"a":"A"}`)
	write(t, clean, "es.json", `{"a":"B"}`)
	src := t.TempDir()
	write(t, src, "x.ts", "t('a')\n")
	if code, out, _ := run("catalog", clean, "--base=en", "--src", src); code != 0 || !strings.Contains(out, `"command": "catalog"`) {
		t.Fatalf("clean catalog: code %d out %q", code, out)
	}
}

func TestRunIsDeterministic(t *testing.T) {
	dir := catalogFixture(t)
	src := t.TempDir()
	write(t, src, "b.html", "<button>Save</button>\n<p>Hello world</p>\n")
	write(t, src, "a.ts", "n === 1 ? \"item\" : \"items\"\n")
	for _, args := range [][]string{{"scan", src}, {"scan", src, "--format", "md"}, {"catalog", dir, "--base", "en", "--src", src}} {
		c1, o1, _ := run(args...)
		c2, o2, _ := run(args...)
		if c1 != c2 || o1 != o2 {
			t.Fatalf("output differs between runs for %v", args)
		}
	}
}

func TestRunUsageErrors(t *testing.T) {
	dir := t.TempDir()
	tests := [][]string{
		{},
		{"explode"},
		{"scan"},
		{"scan", dir, "--format", "xml"},
		{"scan", dir, "--bogus"},
		{"scan", dir, "--format"},
		{"scan", dir, dir},
		{"scan", dir, "--base", "en"},
		{"scan", dir, "--src", dir},
		{"catalog", dir},
		{"catalog", "--base", "en"},
	}
	for _, args := range tests {
		code, out, errOut := run(args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "usage") {
			t.Fatalf("args %v: code %d out %q err %q", args, code, out, errOut)
		}
	}
}

func TestRunInputErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	if code, _, errOut := run("scan", missing); code != 2 || !strings.Contains(errOut, "io") {
		t.Fatalf("missing path: code %d err %q", code, errOut)
	}
	if code, _, _ := run("catalog", missing, "--base", "en"); code != 2 {
		t.Fatalf("missing catalog dir: code %d", code)
	}
}

func TestRunHelp(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		code, out, _ := run(flag)
		if code != 0 || !strings.Contains(out, "i18n-audit scan") {
			t.Fatalf("%s: code %d out %q", flag, code, out)
		}
	}
}

func TestMarkdownEscapesCells(t *testing.T) {
	root := t.TempDir()
	write(t, root, "en.json", `{"a|b":"A"}`)
	write(t, root, "es.json", `{}`)
	code, out, _ := run("catalog", root, "--base", "en", "--format", "md")
	if code != 1 || !strings.Contains(out, `es.json (a\|b)`) {
		t.Fatalf("code %d out %q", code, out)
	}
}
