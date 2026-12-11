//ff:func feature=stml type=util control=sequence
//ff:what fileName — 경로에서 .html을 뺀 파일 이름(페이지·레이아웃 이름)
package stml

import (
	"path/filepath"
	"strings"
)

// fileName returns the base name of path without ".html": the name of a
// page or layout.
func fileName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".html")
}
