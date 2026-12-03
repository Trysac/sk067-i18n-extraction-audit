package i18nextractionaudit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

const (
	// MaxFileBytes is the largest source file that is read.
	MaxFileBytes = 1 << 20

	// MaxCatalogBytes is the largest translation catalog that is read.
	MaxCatalogBytes = 5 << 20

	// MaxFiles is the largest number of source files collected from a tree.
	MaxFiles = 5000

	// MaxLineBytes is the longest line analysed; longer lines are treated as minified and skipped.
	MaxLineBytes = 4000

	// MaxKeys is the largest number of keys accepted in one catalog.
	MaxKeys = 100000

	// MaxDepth is the deepest JSON nesting accepted in a catalog.
	MaxDepth = 20
)

const (
	// CodeUsage marks invalid command line usage or arguments.
	CodeUsage = "usage"

	// CodeIO marks a file system failure.
	CodeIO = "io"

	// CodeLimit marks an input that exceeds a named size or depth limit.
	CodeLimit = "limit"

	// CodeParse marks malformed catalog content.
	CodeParse = "parse"
)

// Error is the single error type of this library.
type Error struct {
	// Code is a stable machine-readable identifier.
	Code string

	// Message is a short human-readable description.
	Message string
}

// Error implements the error interface; the message is capped at 200 characters.
func (e *Error) Error() string {
	return "i18nextractionaudit: " + e.Code + ": " + truncate(e.Message, 200)
}

func newErr(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Finding is one audit result.
type Finding struct {
	// Rule is the rule id, for example R01.
	Rule string `json:"rule"`

	// Severity is error or warning.
	Severity string `json:"severity"`

	// File is the slash-separated path relative to the analysed root.
	File string `json:"file"`

	// Line is the 1-based line, or 0 for catalog findings.
	Line int `json:"line,omitempty"`

	// Key is the translation key for catalog findings.
	Key string `json:"key,omitempty"`

	// Message explains the finding without copying translation values.
	Message string `json:"message"`

	// Snippet is the trimmed source line for scan findings.
	Snippet string `json:"snippet,omitempty"`
}

// Coverage is the translation coverage of one language against the base.
type Coverage struct {
	// Language is the catalog file stem.
	Language string `json:"language"`

	// Total is the number of base keys.
	Total int `json:"total"`

	// Translated is the number of base keys present and non-empty.
	Translated int `json:"translated"`

	// Missing is the number of base keys absent or empty.
	Missing int `json:"missing"`

	// Percent is the integer percentage of translated keys.
	Percent int `json:"percent"`
}

// Report is the result of a command.
type Report struct {
	// Command is scan or catalog.
	Command string `json:"command"`

	// Findings are ordered by file, line, rule and key.
	Findings []Finding `json:"findings"`

	// Coverage is the per-language matrix of the catalog command.
	Coverage []Coverage `json:"coverage,omitempty"`
}

var ruleSeverity = map[string]string{"R01": "warning", "R02": "warning", "R03": "warning", "R04": "warning", "R05": "warning", "R06": "error", "R07": "error", "R08": "warning"}

var ruleMessage = map[string]string{
	"R01": "visible text is embedded in markup or a UI call; extract it to a translation key",
	"R02": "translatable text is concatenated; use one message with placeholders",
	"R03": "plural is chosen by hand; use ICU plural rules",
	"R04": "date uses a fixed format or no locale; pass a locale or use Intl",
	"R05": "currency symbol or number separator is fixed; use locale-aware number formatting",
	"R06": "key is present in the base language but missing or empty here",
	"R08": "key is not used in the source code",
}

var (
	markupRe = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9.-]*)(?:\s[^<>]*)?>([^<>{}$]+)</`)
	attrRe   = regexp.MustCompile(`\b(?:placeholder|title|alt|aria-label|label)="([^"{}]*)"`)
	callRe   = regexp.MustCompile(`\b(?:alert|setTitle|setText|setLabel|showToast|toast(?:\.\w+)?|Text|Label)\(\s*["']([^"']*)["']`)
	entityRe = regexp.MustCompile(`&#?\w+;`)
)

var rawTextTags = map[string]bool{"code": true, "pre": true, "kbd": true, "script": true, "style": true}

var concatRes = []*regexp.Regexp{
	regexp.MustCompile(`(?:\$t|\bt|\btranslate|\bgettext)\(\s*["'][^"']*["'][^()]*\)\s*\+`),
	regexp.MustCompile(`\+\s*(?:\$t|\bt|\btranslate|\bgettext)\(\s*["']`),
	regexp.MustCompile(`\bgetString\([^)]*\)\s*\+`),
}

var pluralRes = []*regexp.Regexp{
	regexp.MustCompile("(?:[=!]==?|>)\\s*1\\s*\\?\\s*[^:]*[\"'\x60]"),
	regexp.MustCompile(`\bif\s*\(\s*[\w.]+\s*==\s*1\s*\)\s*["']`),
}

var dateRes = []*regexp.Regexp{
	regexp.MustCompile(`\btoLocale(?:Date|Time)?String\(\s*(?:undefined\s*)?[,)]`),
	regexp.MustCompile(`\bIntl\.DateTimeFormat\(\s*\)`),
	regexp.MustCompile(`\b(?:SimpleDateFormat|DateFormat|ofPattern|format|strftime)\(\s*["'][^"']*(?:yyyy|YYYY|MM/|/MM|dd/|/dd|DD/|/DD|%Y|%m|%d)`),
}

var moneyRes = []*regexp.Regexp{
	regexp.MustCompile(`[€£¥]\s*[\d{$]`),
	regexp.MustCompile(`[\d}]\s*[€£¥]`),
	regexp.MustCompile("[\"'\x60]\\s*[€£¥]\\s*[\"'\x60]"),
	regexp.MustCompile("[\"'\x60][^\"'\x60]*\\$\\s?\\d"),
	regexp.MustCompile(`["']\$["']\s*\+|\+\s*["']\$["']`),
	regexp.MustCompile(`\.toFixed\(\d*\)\.replace\(`),
	regexp.MustCompile(`\.replace\(\s*["'][.,]["']\s*,\s*["'][.,]["']`),
}

type detector struct {
	rule  string
	match func(string) bool
}

var detectors = []detector{
	{"R01", detectEmbeddedText},
	{"R02", anyMatch(concatRes)},
	{"R03", anyMatch(pluralRes)},
	{"R04", anyMatch(dateRes)},
	{"R05", anyMatch(moneyRes)},
}

func anyMatch(res []*regexp.Regexp) func(string) bool {
	return func(s string) bool {
		for _, re := range res {
			if re.MatchString(s) {
				return true
			}
		}
		return false
	}
}

func detectEmbeddedText(line string) bool {
	for _, m := range markupRe.FindAllStringSubmatch(line, -1) {
		if rawTextTags[strings.ToLower(m[1])] {
			continue
		}
		if humanText(m[2]) {
			return true
		}
	}
	for _, re := range []*regexp.Regexp{attrRe, callRe} {
		for _, m := range re.FindAllStringSubmatch(line, -1) {
			if humanText(m[1]) {
				return true
			}
		}
	}
	return false
}

// humanText reports whether s looks like text a person reads, not a technical token.
func humanText(s string) bool {
	s = strings.TrimSpace(entityRe.ReplaceAllString(s, " "))
	s = strings.TrimRight(s, ".!?:,;")
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 2 {
		return false
	}
	if !strings.ContainsAny(s, " \t") && strings.ContainsAny(s, "_./:#@\\") {
		return false
	}
	return true
}

func isCommentLine(trimmed string) bool {
	for _, prefix := range []string{"//", "/*", "*", "#", "<!--"} {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

// ScanSource applies rules R01 to R05 to one source text. File is only a label.
// A line containing i18n-ignore is skipped. Findings are ordered by line.
func ScanSource(file, content string) []Finding {
	findings := []Finding{}
	for i, raw := range strings.Split(content, "\n") {
		line := strings.TrimRight(raw, "\r")
		if len(line) > MaxLineBytes || strings.Contains(line, "i18n-ignore") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if isCommentLine(trimmed) {
			continue
		}
		lineNo := i + 1
		for _, d := range detectors {
			if d.match(line) {
				findings = append(findings, Finding{Rule: d.rule, Severity: ruleSeverity[d.rule], File: file, Line: lineNo, Message: ruleMessage[d.rule], Snippet: truncate(trimmed, 80)})
			}
		}
	}
	return findings
}

var scanExts = map[string]bool{".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".vue": true, ".html": true, ".kt": true, ".swift": true, ".dart": true}

var skipDirs = map[string]bool{"node_modules": true, ".git": true, "vendor": true, "dist": true, "build": true, "__tests__": true, "__mocks__": true, "test": true, "tests": true, "testdata": true, "fixtures": true}

func isTestFile(name string) bool {
	lower := strings.ToLower(name)
	for _, marker := range []string{".test.", ".spec.", ".stories.", "_test."} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return strings.HasSuffix(strings.TrimSuffix(name, filepath.Ext(name)), "Test")
}

type sourceFile struct {
	abs string
	rel string
}

// collectFiles lists supported source files below root in a stable order.
func collectFiles(root string) ([]sourceFile, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, newErr(CodeIO, "cannot access %s", root)
	}
	if !info.IsDir() {
		return []sourceFile{{abs: root, rel: filepath.Base(root)}}, nil
	}
	var files []sourceFile
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !scanExts[strings.ToLower(filepath.Ext(d.Name()))] || isTestFile(d.Name()) {
			return nil
		}
		if len(files) >= MaxFiles {
			return newErr(CodeLimit, "more than %d source files", MaxFiles)
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		files = append(files, sourceFile{abs: path, rel: filepath.ToSlash(rel)})
		return nil
	})
	if walkErr != nil {
		var ae *Error
		if errors.As(walkErr, &ae) {
			return nil, ae
		}
		return nil, newErr(CodeIO, "cannot walk %s", root)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files, nil
}

func readLimited(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, newErr(CodeIO, "cannot stat %s", filepath.Base(path))
	}
	if info.Size() > limit {
		return nil, newErr(CodeLimit, "%s exceeds %d bytes", filepath.Base(path), limit)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, newErr(CodeIO, "cannot read %s", filepath.Base(path))
	}
	return data, nil
}

// Scan applies rules R01 to R05 to every supported source file below root.
// Test files, test folders and dependency folders are skipped. Source code is
// only read as text and never executed.
func Scan(root string) (Report, error) {
	files, err := collectFiles(root)
	if err != nil {
		return Report{}, err
	}
	findings := []Finding{}
	for _, f := range files {
		data, err := readLimited(f.abs, MaxFileBytes)
		if err != nil {
			return Report{}, err
		}
		findings = append(findings, ScanSource(f.rel, string(data))...)
	}
	sortFindings(findings)
	return Report{Command: "scan", Findings: findings}, nil
}

func sortFindings(findings []Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Key < b.Key
	})
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
