package i18nextractionaudit_test

import (
	"os"
	"strings"
	"testing"
)

func TestReadmeSectionsAndDocs(t *testing.T) {
	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(b)
	for _, h := range []string{"## Install", "## Usage", "## Exit codes"} {
		if !strings.Contains(readme, h) {
			t.Errorf("README.md lacks %q", h)
		}
	}
	if n := strings.Count(readme, "\n"); n > 70 {
		t.Errorf("README.md has %d lines", n)
	}
	for _, f := range []string{"docs/usage.md", "docs/rules.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestLiteSkillFrontmatter(t *testing.T) {
	b, err := os.ReadFile("skill/i18n-extraction-audit/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.HasPrefix(s, "---\n") || !strings.Contains(s, "name: i18n-extraction-audit") {
		t.Error("bad frontmatter")
	}
	if !strings.Contains(s, "Use when") && !strings.Contains(s, "Use before sending strings to translators.") {
		t.Error("description lacks its usage clause")
	}
}

// The private pack is never read here; these are only the documented layout names.
func TestPrivatePackLayoutNames(t *testing.T) {
	names := []string{"pro/i18n-extraction-audit/", "templates/report.md", "pro/listing.md"}
	for _, n := range names {
		if strings.HasPrefix(n, "/") || strings.Contains(n, "..") {
			t.Errorf("bad layout name %q", n)
		}
	}
}
