package i18nextractionaudit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var literalRe = regexp.MustCompile("[\"'\x60]([^\"'\x60\\s]+)[\"'\x60]")

// Catalog compares the JSON catalogs in dir, one file per language, against
// the base language. It reports missing keys (R06) and placeholder mismatches
// (R07). When src is not empty it also reports base keys unused in the code
// below src (R08). Translation values are never copied into findings.
func Catalog(dir, base, src string) (Report, error) {
	if base == "" {
		return Report{}, newErr(CodeUsage, "base language is required")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Report{}, newErr(CodeIO, "cannot read directory %s", dir)
	}
	cats := map[string]map[string]string{}
	names := map[string]string{}
	var langs []string
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if !e.Type().IsRegular() || !strings.EqualFold(ext, ".json") {
			continue
		}
		lang := strings.TrimSuffix(e.Name(), ext)
		keys, err := loadCatalog(filepath.Join(dir, e.Name()))
		if err != nil {
			return Report{}, err
		}
		cats[lang] = keys
		names[lang] = e.Name()
		langs = append(langs, lang)
	}
	baseKeys, ok := cats[base]
	if !ok {
		return Report{}, newErr(CodeUsage, "base catalog %s.json not found in %s", base, dir)
	}
	sort.Strings(langs)
	baseList := make([]string, 0, len(baseKeys))
	for k := range baseKeys {
		baseList = append(baseList, k)
	}
	sort.Strings(baseList)

	findings := []Finding{}
	var coverage []Coverage
	for _, lang := range langs {
		if lang == base {
			continue
		}
		keys := cats[lang]
		c := Coverage{Language: lang, Total: len(baseList)}
		for _, k := range baseList {
			v, present := keys[k]
			if !present || strings.TrimSpace(v) == "" {
				c.Missing++
				findings = append(findings, Finding{Rule: "R06", Severity: ruleSeverity["R06"], File: names[lang], Key: k, Message: ruleMessage["R06"]})
				continue
			}
			c.Translated++
			want, got := placeholders(baseKeys[k]), placeholders(v)
			if !equalStrings(want, got) {
				msg := truncate(fmt.Sprintf("placeholders differ from %s: expected [%s], found [%s]", base, strings.Join(want, ","), strings.Join(got, ",")), 200)
				findings = append(findings, Finding{Rule: "R07", Severity: ruleSeverity["R06"], File: names[lang], Key: k, Message: msg})
			}
		}
		c.Percent = 100
		if c.Total > 0 {
			c.Percent = c.Translated * 100 / c.Total
		}
		coverage = append(coverage, c)
	}

	if src != "" {
		used, prefixes, err := usedLiterals(src)
		if err != nil {
			return Report{}, err
		}
		for _, k := range baseList {
			if !isUsed(k, used, prefixes) {
				findings = append(findings, Finding{Rule: "R08", Severity: ruleSeverity["R08"], File: names[base], Key: k, Message: ruleMessage["R08"]})
			}
		}
	}
	sortFindings(findings)
	return Report{Command: "catalog", Findings: findings, Coverage: coverage}, nil
}

func loadCatalog(path string) (map[string]string, error) {
	data, err := readLimited(path, MaxCatalogBytes)
	if err != nil {
		return nil, err
	}
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, newErr(CodeParse, "invalid JSON in %s", filepath.Base(path))
	}
	obj, ok := root.(map[string]any)
	if !ok {
		return nil, newErr(CodeParse, "%s must contain a JSON object", filepath.Base(path))
	}
	out := map[string]string{}
	if err := flatten("", obj, 0, out); err != nil {
		return nil, err
	}
	return out, nil
}

func joinKey(prefix, k string) string {
	if prefix == "" {
		return k
	}
	return prefix + "." + k
}

func flatten(prefix string, v any, depth int, out map[string]string) error {
	if depth > MaxDepth {
		return newErr(CodeLimit, "catalog nesting exceeds %d levels", MaxDepth)
	}
	switch t := v.(type) {
	case string:
		if len(out) >= MaxKeys {
			return newErr(CodeLimit, "catalog has more than %d keys", MaxKeys)
		}
		out[prefix] = t
	case map[string]any:
		for k, child := range t {
			if err := flatten(joinKey(prefix, k), child, depth+1, out); err != nil {
				return err
			}
		}
	case []any:
		for i, child := range t {
			if err := flatten(joinKey(prefix, fmt.Sprint(i)), child, depth+1, out); err != nil {
				return err
			}
		}
	}
	return nil
}

func isIdent(c byte) bool {
	return c == '_' || c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func skipBlock(s string, k int) int {
	depth := 1
	for ; k < len(s); k++ {
		switch s[k] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return k + 1
			}
		}
	}
	return len(s)
}

// placeholders returns the sorted argument names of a message such as
// {name}, {{name}} or an ICU argument {count, plural, ...}. ICU branch text
// is not scanned for further names.
func placeholders(s string) []string {
	set := map[string]bool{}
	for i := 0; i < len(s); {
		if s[i] != '{' {
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] == '{' {
			j++
		}
		k := j
		for k < len(s) && s[k] == ' ' {
			k++
		}
		start := k
		for k < len(s) && isIdent(s[k]) {
			k++
		}
		name := s[start:k]
		for k < len(s) && s[k] == ' ' {
			k++
		}
		next := j
		if name != "" && k < len(s) && (s[k] == '}' || s[k] == ',') {
			set[name] = true
			next = k
			if s[k] == ',' {
				next = skipBlock(s, k)
			}
		}
		i = next
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// usedLiterals collects the string literals of the code below src. Literals
// that end with a dot or contain a template placeholder are dynamic key prefixes.
func usedLiterals(src string) (map[string]bool, []string, error) {
	files, err := collectFiles(src)
	if err != nil {
		return nil, nil, err
	}
	used := map[string]bool{}
	var prefixes []string
	for _, f := range files {
		data, err := readLimited(f.abs, MaxFileBytes)
		if err != nil {
			return nil, nil, err
		}
		for _, m := range literalRe.FindAllStringSubmatch(string(data), -1) {
			lit := m[1]
			if i := strings.Index(lit, "${"); i >= 0 {
				if i >= 2 {
					prefixes = append(prefixes, lit[:i])
				}
				continue
			}
			if strings.HasSuffix(lit, ".") && len(lit) >= 2 {
				prefixes = append(prefixes, lit)
			}
			used[lit] = true
		}
	}
	return used, prefixes, nil
}

func isUsed(key string, used map[string]bool, prefixes []string) bool {
	if used[key] {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}
