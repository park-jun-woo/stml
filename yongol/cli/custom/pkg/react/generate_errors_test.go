//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateErrors — 생성할 수 없는 입력은 오류(이벤트 키를 fetch가 읽음, 모르는 세션 필드, 없는 op, 키 고리, onLogout 두 번)
package react

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

func TestGenerateErrors(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(in *Input)
		error string
	}{
		{"event key read by a fetch", func(in *Input) {
			p := pageByName(in.Site, "post-detail")
			p.Elements[1].In = obj(ent("id", ref("del", "reason")))
		}, `event key ctx["del"] can only be read by the action it triggers`},
		{"unknown session field", func(in *Input) {
			in.Auth.RefreshField = "refresh"
		}, `ctx["session"]["refresh_token"] is neither`},
		{"op missing", func(in *Input) {
			delete(in.Ops, "GetMe")
		}, "op GetMe is not in Ops"},
		{"key cycle", func(in *Input) {
			p := pageByName(in.Site, "profile")
			for _, el := range p.Elements {
				if el.Name == "GetMe" {
					el.In = obj(ent("x", ref("my-posts")))
				}
			}
		}, "form a cycle"},
		{"route read in a layout", func(in *Input) {
			in.Site.Layouts[0].Elements[2].In = obj(ent("x", ref("route", "id")))
		}, `a layout cannot read ctx["route"]`},
		{"no site", func(in *Input) {
			in.Site = nil
		}, "Input.Site is nil"},
		{"two onLogout props", func(in *Input) {
			c := in.Site.Components["post-view"]
			c.Events = map[string]*stml.Schema{"logout": c.Events["delete"]}
			c.EventOrder = []string{"logout"}
			view := elementNamed(pageByName(in.Site, "post-detail").Elements, "post-view")
			view.Out = obj(ent("logout", ref("del")))
			view.Logout = &stml.Ref{Name: "Logout"}
		}, "gets prop onLogout twice"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := sampleInput(t)
			c.edit(&in)
			_, err := Generate(in)
			if err == nil || !strings.Contains(err.Error(), c.error) {
				t.Fatalf("error %v, want %q", err, c.error)
			}
		})
	}
}
