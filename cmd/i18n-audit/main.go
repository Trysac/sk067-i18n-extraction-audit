// Command i18n-audit audits source code and translation catalogs for i18n readiness.
package main

import (
	"os"

	i18nextractionaudit "github.com/Trysac/sk067-i18n-extraction-audit"
)

func main() {
	os.Exit(i18nextractionaudit.Run(os.Args[1:], os.Stdout, os.Stderr))
}
