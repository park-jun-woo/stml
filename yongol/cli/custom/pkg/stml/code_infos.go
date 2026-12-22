package stml

import (
	_ "embed"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos is every diagnostic code of STML from codes.yaml, the single
// source of the codes (retired ones included): the parse codes (STP-*),
// the checks (STV-*) and the lint (STL-*), with summary, legacy names,
// explanation, example, fix and basis. The constants in codes_gen.go are
// generated from the same file.
var CodeInfos = diagnostic.MustParseCodes(codesYAML)
