//ff:func feature=stml type=rule control=sequence
//ff:what cycleAt — 키 하나가 고리에 있고 그 고리에서 가장 작은 이름이면 진단한다
package stml

import (
	"fmt"
	"slices"
	"strings"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// cycleAt reports the cycle through name, once per cycle: at its smallest
// key, on that key's first writer.
func cycleAt(s *scope, g map[string][]string, name string) []finding {
	if !judge(policy.CheckingSTV050, map[string]any{"reachable": reach(g, name, map[string]bool{}), "name": name}) {
		return nil
	}
	members := cycleMembers(g, name)
	if members[0] != name {
		return nil
	}
	return []finding{{s.Keys[name].Writers[0].Ref.Pos, fmt.Sprintf("ctx keys feed themselves with no user event in between: %s", strings.Join(slices.Concat(members, members[:1]), " -> ")), "Break the chain: let a component event (a user action) start one of the calls"}}
}
