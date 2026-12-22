//ff:func feature=stml type=util control=sequence
//ff:what diagnosticFile — 파일 전체 위치
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// diagnosticFile returns the position of a whole file.
func diagnosticFile(path string) diagnostic.Pos { return diagnostic.Pos{File: path} }
