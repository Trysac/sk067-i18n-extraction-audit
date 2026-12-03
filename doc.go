// Package i18nextractionaudit audits source code and translation catalogs for
// internationalization readiness.
//
// ScanSource and Scan apply rules R01 to R05 to source files. Catalog applies
// rules R06 to R08 to JSON translation catalogs. Run implements the i18n-audit
// command line on top of both. Nothing is executed, no network is used and no
// environment variable is read.
package i18nextractionaudit
