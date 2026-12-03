// Package i18nextractionaudit is a small, dependency-free Go library: Audit i18n readiness: hardcoded UI strings, concatenation, manual plurals, fixed date/currency formats, missing or mismatched translation keys. Use before sending strings to translators
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package i18nextractionaudit
