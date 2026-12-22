//ff:func feature=stml type=command control=sequence
//ff:what React 프로젝트 파일 구성
package command

import (
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/react"
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func Render(c tm.Context, b tm.Backing) error {
	s, e := tm.Arg[*stml.Site](c, b, "site")
	if e != nil {
		return e
	}
	files, e := react.Generate(react.Input{Site: s, Name: "stml-app", OpenAPI: []byte("openapi: 3.0.3\ninfo: {title: STML, version: '1'}\npaths: {}\n")})
	if e != nil {
		return e
	}
	return b.Set(c, "files", files)
}
