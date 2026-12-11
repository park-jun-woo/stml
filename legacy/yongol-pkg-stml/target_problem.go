//ff:func feature=stml type=util control=selection
//ff:what targetProblem — 이동 대상(고정 경로 또는 페이지 이름)이 풀리지 않는 이유, 풀리면 ""
package stml

import (
	"fmt"
	"strings"
)

// targetProblem says why a navigation target does not resolve: a static
// path matching no page route, or a page name naming no page. "" when it
// resolves.
func targetProblem(site *Site, target string) string {
	static := strings.HasPrefix(target, "/")
	switch {
	case static && !staticTargetFound(site, target):
		return fmt.Sprintf("path %s matches no page route", target)
	case !static && site.Page(target) == nil:
		return fmt.Sprintf("%q is not a page", target)
	default:
		return ""
	}
}
