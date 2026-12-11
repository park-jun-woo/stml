//ff:func feature=stml type=test control=iteration dimension=1
//ff:what Check — 규칙 표 순서가 아니라 위치 순으로 정렬되고 Phase·Level·Code·파일이 맞는지, 위반 없는 사이트는 진단이 없는지 본다
package stml

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"a.html": "<main data-access=\"guest\" data-roles=\"admin\">\n<form data-action=\"A\" data-strip-query=\"zz\">\n<p data-on-error=\"409\">a</p><p data-on-error=\"409\">b</p>\n</form>\n</main>\n",
	})
	site, pd := ParseDir(dir)
	if len(pd) > 0 {
		t.Fatalf("parse diagnostics: %v", pd)
	}
	want := []struct {
		code      string
		level     diagnostic.Level
		line, col int
		msg       string
	}{
		{"STV-024", diagnostic.LevelCheck, 1, 20, `data-roles with data-access "guest"`},
		{"STL-002", diagnostic.LevelLint, 2, 41, `data-strip-query "zz" is not a query this page reads`},
		{"STV-016", diagnostic.LevelCheck, 3, 47, "the error case 409 is declared twice in this action"},
	}
	got := Check(site)
	if len(got) != len(want) {
		t.Fatalf("Check = %v, want %d diagnostics", got, len(want))
	}
	for i, w := range want {
		d := got[i]
		if d.Code != w.code || d.Level != w.level || d.Phase != diagnostic.PhaseValidate || d.Line != w.line || d.Col != w.col || d.Message != w.msg || d.Advice == "" || d.File != filepath.Join(dir, "a.html") {
			t.Errorf("[%d] = %+v, want %s %s %d:%d %q", i, d, w.code, w.level, w.line, w.col, w.msg)
		}
	}
	_, clean := checkSite(t, map[string]string{"b.html": "<main data-access=\"auth\" data-roles=\"admin\"><p>hello</p></main>\n"})
	if len(clean) != 0 {
		t.Errorf("clean site: Check = %v, want none", clean)
	}
	if got := Check(&Site{}); len(got) != 0 {
		t.Errorf("empty site: Check = %v", got)
	}
}
