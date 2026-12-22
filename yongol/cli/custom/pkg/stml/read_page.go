//ff:func feature=stml type=parser control=sequence
//ff:what readPage — 페이지 파일 하나를 읽는다(이름, 뿌리 요소, 요소 목록, 뿌리 속성)
package stml

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readPage reads the page file at path. Route defaults to "/<name>";
// Layout, Access and Roles hold the root's own values until ParseDir
// resolves them with the sitemap.
func readPage(path string, src []byte) (*Page, []diagnostic.Diagnostic) {
	name := strings.TrimSuffix(filepath.Base(path), ".html")
	r := &fileReader{file: path}
	if !pageNameRe.MatchString(name) {
		r.report(diagnostic.Pos{File: path}, CodeStructure, fmt.Sprintf("file name %q is not a page name (lower-case letters, digits, _ and -)", name), "Rename the file, e.g. post-detail.html")
	}
	p := &Page{Name: name, File: path, Route: "/" + name}
	if root := r.root(src); root != nil {
		p.Root = r.readElement(root, nil)
		p.RoutePos = p.Root.Pos
		readRootAttrs(p)
	}
	p.Elements = r.elements
	return p, r.diags
}
