//ff:func feature=stml type=test control=sequence
//ff:what readDiag — 읽기 실패를 STP-001(parse 단계, check 수준)로, 위치는 파일만, 문구는 오류 그대로
package stml

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestReadDiag(t *testing.T) {
	d := readDiag("frontend/users.html", errors.New("open frontend/users.html: permission denied"))
	want := diagnostic.Diagnostic{
		Pos:     diagnostic.Pos{File: "frontend/users.html"},
		Phase:   diagnostic.PhaseParse,
		Level:   diagnostic.LevelCheck,
		Code:    "STP-001",
		Message: "open frontend/users.html: permission denied",
	}
	if d.Pos != want.Pos || d.Phase != want.Phase || d.Level != want.Level || d.Code != want.Code || d.Message != want.Message || d.Advice != "" {
		t.Errorf("readDiag = %+v, want %+v", d, want)
	}
}
