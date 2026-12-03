package i18nextractionaudit_test

import (
	"path/filepath"
	"strings"
	"testing"

	audit "github.com/Trysac/sk067-i18n-extraction-audit"
)

const enJSON = `{"greeting":"Hello {name}","nested":{"bye":"Bye","unused":"Unused"},"only":"Only"}`
const esJSON = `{"greeting":"Hola {nombre}","nested":{"bye":"Adiós"}}`

func catalogFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "i18n/en.json", enJSON)
	write(t, root, "i18n/es.json", esJSON)
	write(t, root, "i18n/README.md", "not a catalog")
	return filepath.Join(root, "i18n")
}

func pairs(findings []audit.Finding) string {
	out := []string{}
	for _, f := range findings {
		out = append(out, f.Rule+":"+f.Key)
	}
	return strings.Join(out, " ")
}

func TestCatalogMissingAndPlaceholders(t *testing.T) {
	rep, err := audit.Catalog(catalogFixture(t), "en", "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pairs(rep.Findings), "R06:nested.unused R06:only R07:greeting"; got != want {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	want := audit.Coverage{Language: "es", Total: 4, Translated: 2, Missing: 2, Percent: 50}
	if len(rep.Coverage) != 1 || rep.Coverage[0] != want {
		t.Fatalf("coverage = %+v", rep.Coverage)
	}
	for _, f := range rep.Findings {
		if f.File != "es.json" {
			t.Fatalf("unexpected file %q", f.File)
		}
		if strings.Contains(f.Message, "Hola") || strings.Contains(f.Message, "Hello") {
			t.Fatalf("translation value leaked: %q", f.Message)
		}
	}
	if msg := rep.Findings[2].Message; msg != "placeholders differ from en: expected [name], found [nombre]" {
		t.Fatalf("unexpected message %q", msg)
	}
}

func TestCatalogOrphans(t *testing.T) {
	dir := catalogFixture(t)
	src := t.TempDir()
	write(t, src, "app.ts", "t(\"greeting\"); t(\"nested.bye\");\n")
	rep, err := audit.Catalog(dir, "en", src)
	if err != nil {
		t.Fatal(err)
	}
	var orphans []audit.Finding
	for _, f := range rep.Findings {
		if f.Rule == "R08" {
			orphans = append(orphans, f)
		}
	}
	if got, want := pairs(orphans), "R08:nested.unused R08:only"; got != want {
		t.Fatalf("orphans = %q, want %q", got, want)
	}
	if orphans[0].File != "en.json" {
		t.Fatalf("orphan file = %q", orphans[0].File)
	}
}

func TestCatalogDynamicPrefixes(t *testing.T) {
	dir := catalogFixture(t)
	src := t.TempDir()
	write(t, src, "a.ts", "t(\"greeting\"); t(\"only\"); t(\"nested.\" + k);\n")
	write(t, src, "b.ts", "t(`nested.${k}`);\n")
	rep, err := audit.Catalog(dir, "en", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Rule == "R08" {
			t.Fatalf("unexpected orphan %+v", f)
		}
	}
}

func TestCatalogClean(t *testing.T) {
	root := t.TempDir()
	write(t, root, "en.json", `{"icu":"{count, plural, one {# item} other {# items}}","dbl":"Hi {{name}}","pos":"{0} of {1}"}`)
	write(t, root, "es.json", `{"icu":"{count, plural, one {# elemento} other {# elementos}}","dbl":"Hola {{ name }}","pos":"{1} de {0}"}`)
	rep, err := audit.Catalog(root, "en", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 0 {
		t.Fatalf("unexpected findings: %+v", rep.Findings)
	}
	if len(rep.Coverage) != 1 || rep.Coverage[0].Percent != 100 {
		t.Fatalf("coverage = %+v", rep.Coverage)
	}
}

func TestCatalogArraysEmptyValuesAndNumbers(t *testing.T) {
	root := t.TempDir()
	write(t, root, "en.json", `{"list":["a","b"],"n":5,"a":"A"}`)
	write(t, root, "fr.json", `{"list":["x"],"a":"  "}`)
	rep, err := audit.Catalog(root, "en", "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pairs(rep.Findings), "R06:a R06:list.1"; got != want {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	if rep.Coverage[0].Percent != 33 {
		t.Fatalf("coverage = %+v", rep.Coverage)
	}
}

func TestCatalogPlaceholderDifferences(t *testing.T) {
	root := t.TempDir()
	write(t, root, "en.json", `{"a":"{x} and {y}","b":"plain","c":"{count, plural, one {#} other {#}}"}`)
	write(t, root, "de.json", `{"a":"{x}","b":"{extra}","c":"{total, plural, one {#} other {#}}"}`)
	rep, err := audit.Catalog(root, "en", "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pairs(rep.Findings), "R07:a R07:b R07:c"; got != want {
		t.Fatalf("findings = %q, want %q", got, want)
	}
}

func TestCatalogOnlyBase(t *testing.T) {
	root := t.TempDir()
	write(t, root, "en.json", `{}`)
	write(t, root, "es.json", `{}`)
	rep, err := audit.Catalog(root, "en", "")
	if err != nil || len(rep.Findings) != 0 || rep.Coverage[0].Percent != 100 {
		t.Fatalf("unexpected result %+v %v", rep, err)
	}
}

func TestCatalogErrors(t *testing.T) {
	root := t.TempDir()
	write(t, root, "ok/en.json", `{"a":"A"}`)
	write(t, root, "bad/en.json", `{not json`)
	write(t, root, "arr/en.json", `["a"]`)
	deep := strings.Repeat(`{"a":`, 25) + `"x"` + strings.Repeat("}", 25)
	write(t, root, "deep/en.json", deep)
	tests := []struct {
		name, dir, base, code string
	}{
		{"empty base", "ok", "", audit.CodeUsage},
		{"missing dir", "nope", "en", audit.CodeIO},
		{"missing base file", "ok", "fr", audit.CodeUsage},
		{"invalid json", "bad", "en", audit.CodeParse},
		{"top level array", "arr", "en", audit.CodeParse},
		{"too deep", "deep", "en", audit.CodeLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := audit.Catalog(filepath.Join(root, tt.dir), tt.base, "")
			if codeOf(err) != tt.code {
				t.Fatalf("error = %v, want code %s", err, tt.code)
			}
		})
	}
	_, err := audit.Catalog(filepath.Join(root, "ok"), "en", filepath.Join(root, "missing-src"))
	if codeOf(err) != audit.CodeIO {
		t.Fatalf("bad src should be an io error: %v", err)
	}
}
