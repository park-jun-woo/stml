package stml

// File names in a frontend directory.
const (
	SitemapFile   = "sitemap.html" // the site tree, beside the pages
	LayoutsDir    = "layouts"      // layout files
	ComponentsDir = "components"   // island components (*.tsx)
)

// The diagnostic code constants (CodeRead, CodeSyntax, ..., CodeSTV001,
// ...) are generated into codes_gen.go from codes.yaml. Every parse code is
// LevelCheck except CodeOverride (STL-001): the parser never drops input
// silently, and checks do not run on a site that failed to parse.

// SortQuery is the URL query a data-sort-key header and data-default-sort
// write (temporary decision 6: list state lives in the URL query).
const SortQuery = "sort"
