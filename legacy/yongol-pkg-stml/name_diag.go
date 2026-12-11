//ff:func feature=stml type=util control=sequence
//ff:what nameDiag — 페이지·레이아웃 파일 이름이 이름 꼴이 아니면 진단(다른 파일이 그 이름으로 가리킬 수 없다)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// nameDiag reports a page or layout file whose name (without .html) is not
// a page name: data-link, data-layout and the sitemap could not refer to
// it, and the route derivation would be meaningless ("-detail.html").
func nameDiag(file, name string) []diagnostic.Diagnostic {
	if isPageName(name) {
		return nil
	}
	return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: file, Line: 1, Col: 1}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeStructure, Message: fmt.Sprintf("file name %q is not a page name", name), Advice: "Rename the file: lower-case words joined by - (e.g. post-detail.html)"}}
}
