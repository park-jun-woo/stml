//ff:func feature=stml type=parser control=selection
//ff:what readEntry — 프런트 폴더 항목 하나를 종류대로 읽는다(사이트맵, 페이지, layouts/, components/, 다른 폴더의 .html은 진단)
package stml

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readEntry reads one entry of the frontend directory into site. A name
// ending in .html is read as a file even when it is a directory, so the
// read failure is reported. Other files are not STML and are left alone.
func readEntry(site *Site, dir string, e os.DirEntry) []diagnostic.Diagnostic {
	path := filepath.Join(dir, e.Name())
	switch {
	case e.Name() == SitemapFile:
		return readSitemapFile(site, path)
	case strings.HasSuffix(e.Name(), ".html"):
		return readPageFile(site, path)
	case e.IsDir() && e.Name() == LayoutsDir:
		return readLayoutsDir(site, path)
	case e.IsDir() && e.Name() == ComponentsDir:
		return readComponentsDir(site, path)
	case e.IsDir():
		return strayHTML(path)
	}
	return nil
}
