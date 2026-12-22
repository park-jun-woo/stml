//ff:func feature=contract type=util control=sequence
//ff:what yamlErrorPos — yaml.v3 오류 문구의 "line N"에서 위치를 얻는다(없으면 파일만)
package stml

import (
	"regexp"
	"strconv"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// yamlLineRe finds the line number yaml.v3 writes into its errors.
var yamlLineRe = regexp.MustCompile(`line (\d+)`)

// yamlErrorPos returns the line a yaml.v3 error names, or the file alone.
func yamlErrorPos(path string, err error) diagnostic.Pos {
	m := yamlLineRe.FindStringSubmatch(err.Error())
	if m == nil {
		return diagnostic.Pos{File: path}
	}
	line, _ := strconv.Atoi(m[1])
	return diagnostic.Pos{File: path, Line: line}
}
