//ff:func feature=stml type=parser control=sequence
//ff:what readLayout — 레이아웃 파일 하나를 읽는다(이름, 뿌리 요소, 요소 목록)
package stml

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readLayout reads the layout file at path.
func readLayout(path string, src []byte) (*Layout, []diagnostic.Diagnostic) {
	name := strings.TrimSuffix(filepath.Base(path), ".html")
	r := &fileReader{file: path, layout: true}
	if !pageNameRe.MatchString(name) {
		r.report(diagnostic.Pos{File: path}, CodeStructure, fmt.Sprintf("file name %q is not a layout name (lower-case letters, digits, _ and -)", name), "Rename the file, e.g. layouts/main.html")
	}
	l := &Layout{Name: name, File: path}
	if root := r.root(src); root != nil {
		l.Root = r.readElement(root, nil)
	}
	l.Elements = r.elements
	return l, r.diags
}
