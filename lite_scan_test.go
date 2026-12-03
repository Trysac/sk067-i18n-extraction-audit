package i18nextractionaudit_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runLite(t *testing.T, args ...string) (int, string) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}
	script, err := filepath.Abs(filepath.Join("skill", "i18n-extraction-audit", "scripts", "scan.sh"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(sh, append([]string{script}, args...)...)
	out, err := cmd.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, string(out)
}

func TestLiteScanRules(t *testing.T) {
	cases := []struct{ rule, positive string }{
		{"R01", "<button>Save</button>\n"},
		{"R02", "const m = t(\"hello\") + name;\n"},
		{"R03", "const s = n === 1 ? \"item\" : \"items\";\n"},
		{"R04", "const d = now.toLocaleDateString();\n"},
		{"R05", "const p = \"$5\";\n"},
	}
	dir := t.TempDir()
	neg := filepath.Join(dir, "clean.tsx")
	if err := os.WriteFile(neg, []byte("const a = <b>{t(\"x\")}</b>;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := runLite(t, neg); code != 0 || out != "" {
		t.Fatalf("clean: code %d out %q", code, out)
	}
	for _, c := range cases {
		pos := filepath.Join(dir, c.rule+".tsx")
		if err := os.WriteFile(pos, []byte(c.positive), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out := runLite(t, pos)
		if code != 1 || !strings.Contains(out, pos+":1: "+c.rule+" ") {
			t.Fatalf("%s positive: code %d out %q", c.rule, code, out)
		}
	}
}

func TestLiteScanUsageErrors(t *testing.T) {
	if code, _ := runLite(t); code != 2 {
		t.Fatalf("no args: code %d", code)
	}
	if code, _ := runLite(t, filepath.Join(t.TempDir(), "missing.tsx")); code != 2 {
		t.Fatalf("missing file: code %d", code)
	}
}
