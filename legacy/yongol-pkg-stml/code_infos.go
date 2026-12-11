//ff:func feature=stml type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(은퇴 포함)를 돌려준다
package stml

import (
	_ "embed"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of STML from codes.yaml, the
// single source of the codes: the parse codes (STP-*, STL-001) and the
// single-SSOT rules (STV-*, STL-*), with summary, legacy names and explain
// text. The constants in codes_gen.go are generated from the same file;
// the yongl CLI prints it (yongl stml codes, yongl explain <CODE>).
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
