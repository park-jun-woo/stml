//ff:func feature=stml type=parser control=sequence
//ff:what strayHTML — STML이 읽지 않는 폴더 아래의 .html 파일마다 STP-010 진단(못 읽는 곳은 STP-001)
package stml

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// strayHTML reports every .html file below dir: STML does not read it, so
// a page put there would silently not exist. A directory or entry that
// cannot be read is STP-001, not skipped silently.
func strayHTML(dir string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	_ = filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			out = append(out, readDiag(path, err))
			return nil
		}
		if !e.IsDir() && strings.HasSuffix(path, ".html") {
			out = append(out, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeNotRead, Message: "this .html file is not read: pages sit directly in the frontend directory, layouts in layouts/", Advice: "Move it, or remove it"})
		}
		return nil
	})
	return out
}
