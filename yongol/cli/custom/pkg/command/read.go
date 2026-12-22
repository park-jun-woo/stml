//ff:func feature=stml type=command control=sequence
//ff:what 지정한 화면 경로 파싱
package command

import (
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
	tm "github.com/tangine/tangine/go/pkg/tangine"
	"path/filepath"
)

func Read(c tm.Context, b tm.Backing) error {
	d, e := directory(c, b, "dir")
	if e != nil {
		return e
	}
	sub, e := tm.Arg[string](c, b, "sub")
	if e != nil {
		return e
	}
	s, ds := stml.ParseDir(filepath.Join(d, sub))
	if e = b.Set(c, "site", s); e != nil {
		return e
	}
	return b.Set(c, "diagnostics", ds)
}
