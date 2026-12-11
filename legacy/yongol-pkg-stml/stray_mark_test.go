//ff:func feature=stml type=test-helper control=selection
//ff:what strayMark — strayHTML 진단 하나의 표시(STP-010은 "", 경로 든 STP-001은 "(STP-001)", 그 밖은 "(bad)")
package stml

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// strayMark marks a diagnostic of strayHTML for comparison: "" for a
// STP-010 with advice, "(STP-001)" for a read error naming its path,
// "(bad)" for anything else or a wrong phase, level or line.
func strayMark(d diagnostic.Diagnostic) string {
	switch {
	case d.Phase != diagnostic.PhaseParse || d.Level != diagnostic.LevelCheck || d.Line != 0:
		return "(bad)"
	case d.Code == CodeNotRead && d.Advice != "":
		return ""
	case d.Code == CodeRead && strings.Contains(d.Message, d.File):
		return "(" + CodeRead + ")"
	default:
		return "(bad)"
	}
}
