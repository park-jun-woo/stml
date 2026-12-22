//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleRolesAccess — 역할이 있는 페이지의 접근이 auth가 아니면 진단한다(STV-024)
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// ruleRolesAccess reports pages with roles whose effective access is not
// auth: roles are claims of a signed-in user.
func ruleRolesAccess(f *facts) []finding {
	var out []finding
	for _, p := range f.Site.Pages {
		if judge(policy.CheckingSTV024, map[string]any{"roles": len(p.Roles), "access": p.Access}) {
			out = append(out, finding{pagePos(p), fmt.Sprintf("page %s has data-roles but its access is not auth (data-access=%q, from the page or the sitemap)", p.Name, p.Access), `Write data-access="auth" on the page root or its sitemap item or block`})
		}
	}
	return out
}
