package stml

import _ "embed"

// Grammar is GRAMMAR.md: how to write STML from scratch (file layout,
// elements and kinds, attributes, data-in and data-out blocks, ctx
// reserved keys, component contracts, the sitemap and the checks), in
// Korean.
//
//go:embed GRAMMAR.md
var Grammar string
