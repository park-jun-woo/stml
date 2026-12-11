package stml

import _ "embed"

// Grammar is GRAMMAR.md: how to write STML from scratch (file layout,
// elements, attributes per kind of file, value grammar, a full example
// and common mistakes), in Korean. yongl stml grammar prints it.
//
//go:embed GRAMMAR.md
var Grammar string
