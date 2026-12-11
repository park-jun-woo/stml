//ff:func feature=stml type=util control=sequence
//ff:what readDiag — 파일·폴더를 읽지 못한 진단(STP-001)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// readDiag reports that path could not be read.
func readDiag(path string, err error) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()}
}
