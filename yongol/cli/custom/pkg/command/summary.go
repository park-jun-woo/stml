//ff:func feature=stml type=command control=sequence
//ff:what 검증한 페이지 수 출력
package command

import (
	"fmt"
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func Summary(c tm.Context, b tm.Backing) error {
	s, e := tm.Arg[*stml.Site](c, b, "site")
	if e != nil {
		return e
	}
	_, e = fmt.Printf("validate OK (%d pages)\n", len(s.Pages))
	return e
}
