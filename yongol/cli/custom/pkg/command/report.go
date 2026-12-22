//ff:func feature=stml type=command control=sequence
//ff:what 진단 출력 및 오류 수 집계
package command

import (
	"fmt"
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
	tm "github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func Report(c tm.Context, b tm.Backing) error {
	ds, e := tm.OptArg[[]diagnostic.Diagnostic](c, b, "diagnostics")
	if e != nil {
		return e
	}
	n := 0
	for _, d := range ds {
		fmt.Fprintf(os.Stderr, "%s:%d:%d: %s [%s] %s\n", d.File, d.Line, d.Col, d.Code, d.Level, d.Message)
		if d.Level == diagnostic.LevelCheck {
			n++
		}
	}
	return b.Set(c, "errors", n)
}
