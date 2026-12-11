//ff:func feature=stml type=test control=iteration dimension=1
//ff:what strayHTML — 폴더 아래 모든 깊이의 .html 파일마다 STP-010(.html 이름의 폴더·다른 확장자는 아님), 없거나 못 읽는 폴더는 STP-001
package stml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrayHTML(t *testing.T) {
	files := map[string]string{
		"x/a.html":          "<main></main>",
		"x/b/c.html":        "",
		"x/b/한글.html":       "",
		"x/note.txt":        "",
		"x/d.html/keep.txt": "",
		"x/e.htm":           "",
		"x/f.HTML":          "",
		"y/keep.txt":        "",
		"z/keep.txt":        "",
	}
	cases := []struct{ sub, want string }{
		{"x", "x/a.html x/b/c.html x/b/한글.html"},
		{"x/b", "x/b/c.html x/b/한글.html"},
		{"y", ""},
		{"missing", "missing(STP-001)"},
		{"z", "z/locked(STP-001)"},
	}
	dir := writeSite(t, files)
	locked := filepath.Join(dir, "z", "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)
	for _, c := range cases {
		var got []string
		for _, d := range strayHTML(filepath.Join(dir, c.sub)) {
			got = append(got, strings.TrimPrefix(d.File, dir+"/")+strayMark(d))
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("strayHTML(%s) = %s, want %s", c.sub, g, c.want)
		}
	}
}
