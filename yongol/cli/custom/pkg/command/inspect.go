//ff:func feature=stml type=command control=sequence
//ff:what 단독 검사 35개 실행
package command

import (
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func Inspect(c tm.Context, b tm.Backing) error {
	s, e := tm.Arg[*stml.Site](c, b, "site")
	if e != nil {
		return e
	}
	return b.Set(c, "diagnostics", stml.Check(s))
}
