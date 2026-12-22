//ff:func feature=stml type=command control=sequence
//ff:what 페이지 JSON 출력
package command

import (
	"encoding/json"
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
	tm "github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func JSON(c tm.Context, b tm.Backing) error {
	s, e := tm.Arg[*stml.Site](c, b, "site")
	if e != nil {
		return e
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(s.Pages)
}
