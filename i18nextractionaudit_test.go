package i18nextractionaudit_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	audit "github.com/Trysac/sk067-i18n-extraction-audit"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rulesOf(findings []audit.Finding) []string {
	out := []string{}
	for _, f := range findings {
		out = append(out, f.Rule)
	}
	return out
}

func codeOf(err error) string {
	var ae *audit.Error
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

func TestScanSourceRules(t *testing.T) {
	tests := []struct {
		name, line, want string
	}{
		{"R01 button text", "<button>Save</button>", "R01"},
		{"R01 placeholder attribute", `<input placeholder="Your name">`, "R01"},
		{"R01 alert call", `alert("Saved!")`, "R01"},
		{"R01 Text widget", `Text("Hello there")`, "R01"},
		{"R01 clean translated call", `<button>{t("save")}</button>`, ""},
		{"R01 code tag is technical", "<code>npm_install now</code>", ""},
		{"R01 entity only", "<span>&nbsp;</span>", ""},
		{"R01 technical token", "<b>OK_CODE</b>", ""},
		{"R01 single letter", "<a href=\"/x\">x</a>", ""},
		{"R01 comment line", "// <button>Save</button>", ""},
		{"R01 ignore marker", "<p>Save</p> // i18n-ignore", ""},
		{"R01 debug log", `console.log("debug")`, ""},
		{"R02 t then variable", `t("hello") + name`, "R02"},
		{"R02 variable then t", `name + t("bye")`, "R02"},
		{"R02 getString", "getString(R.string.hi) + user", "R02"},
		{"R02 placeholders are fine", `t("hello", { name })`, ""},
		{"R02 plain arithmetic", "const n = a + b", ""},
		{"R03 ternary", `n === 1 ? "item" : "items"`, "R03"},
		{"R03 kotlin if", `if (count == 1) "item" else "items"`, "R03"},
		{"R03 other number", `n === 10 ? "a" : "b"`, ""},
		{"R03 no text branch", "n === 1 ? a : b", ""},
		{"R04 no locale", "toLocaleDateString()", "R04"},
		{"R04 undefined locale", "d.toLocaleTimeString(undefined, opts)", "R04"},
		{"R04 fixed pattern", `fmt.format("dd/MM/yyyy")`, "R04"},
		{"R04 java pattern", `new SimpleDateFormat("MM/dd/yyyy")`, "R04"},
		{"R04 Intl without locale", "new Intl.DateTimeFormat()", "R04"},
		{"R04 explicit locale", `d.toLocaleDateString("de-DE")`, ""},
		{"R04 locale variable", "new Intl.DateTimeFormat(locale)", ""},
		{"R04 plain format text", `x.format("Hello add")`, ""},
		{"R05 symbol in text", `const s = "Total: $5.00"`, "R05"},
		{"R05 bare euro", `"€" + price`, "R05"},
		{"R05 fixed separators", `price.toFixed(2).replace(".", ",")`, "R05"},
		{"R05 trailing euro", "`${x} €`", "R05"},
		{"R05 dollar concat", `const sym = "$" + total`, "R05"},
		{"R05 template only", "`${price}`", ""},
		{"R05 Intl currency", `new Intl.NumberFormat(locale, { style: "currency", currency: "EUR" })`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(rulesOf(audit.ScanSource("f.tsx", tt.line)), ",")
			if got != tt.want {
				t.Fatalf("ScanSource(%q) rules = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestScanSourceLinesAndSkips(t *testing.T) {
	content := "const a = 1;\r\n<button>Save</button>\r\n"
	got := audit.ScanSource("ui/a.html", content)
	if len(got) != 1 || got[0].Line != 2 || got[0].File != "ui/a.html" || got[0].Severity != "warning" || got[0].Snippet != "<button>Save</button>" {
		t.Fatalf("unexpected findings: %+v", got)
	}
	size := audit.MaxLineBytes + 1
	long := "<button>Save</button>" + strings.Repeat(" ", size)
	if got := audit.ScanSource("min.js", long); len(got) != 0 {
		t.Fatalf("minified line should be skipped: %+v", got)
	}
}

func TestScanCleanTree(t *testing.T) {
	root := t.TempDir()
	write(t, root, "src/App.tsx", "export function App() {\n  const code = \"npm_install\";\n  return <button>{t(\"save\")}</button>;\n}\n")
	write(t, root, "src/App.test.tsx", "<button>Save</button>\n")
	write(t, root, "src/Card.spec.ts", "<button>Save</button>\n")
	write(t, root, "src/ButtonTest.kt", "Text(\"Hello there\")\n")
	write(t, root, "node_modules/lib/index.js", "<button>Save</button>\n")
	write(t, root, "tests/helper.ts", "<button>Save</button>\n")
	write(t, root, "docs/readme.md", "<button>Save</button>\n")
	rep, err := audit.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Command != "scan" || len(rep.Findings) != 0 {
		t.Fatalf("clean tree must have no findings: %+v", rep)
	}
}

func TestScanFindsAndOrders(t *testing.T) {
	root := t.TempDir()
	write(t, root, "ui/util.ts", "const x = 1;\nconst label = n === 1 ? \"item\" : \"items\";\n")
	write(t, root, "ui/Button.html", "<button>Save</button>\n")
	rep, err := audit.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 2 {
		t.Fatalf("want 2 findings, got %+v", rep.Findings)
	}
	first, second := rep.Findings[0], rep.Findings[1]
	if first.File != "ui/Button.html" || first.Rule != "R01" || first.Line != 1 {
		t.Fatalf("unexpected first finding: %+v", first)
	}
	if second.File != "ui/util.ts" || second.Rule != "R03" || second.Line != 2 {
		t.Fatalf("unexpected second finding: %+v", second)
	}
}

func TestScanSingleFile(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.vue", "<template>\n<p>Hello world</p>\n</template>\n")
	rep, err := audit.Scan(filepath.Join(root, "a.vue"))
	if err != nil || len(rep.Findings) != 1 || rep.Findings[0].File != "a.vue" {
		t.Fatalf("unexpected result: %+v %v", rep, err)
	}
}

func TestScanErrors(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, strings.Repeat("x", 300))
	_, err := audit.Scan(missing)
	if codeOf(err) != audit.CodeIO {
		t.Fatalf("want io error, got %v", err)
	}
	if len(err.Error()) > 230 {
		t.Fatalf("error message not capped: %d", len(err.Error()))
	}
	size := audit.MaxFileBytes + 1
	write(t, root, "big.ts", strings.Repeat("a", size))
	_, err = audit.Scan(root)
	if codeOf(err) != audit.CodeLimit {
		t.Fatalf("want limit error, got %v", err)
	}
	if !strings.HasPrefix(err.Error(), "i18nextractionaudit: limit: ") {
		t.Fatalf("unexpected error text %q", err.Error())
	}
}
