//ff:func feature=react type=test control=sequence
//ff:what TestGenerateLogoutEvent — 계약 이벤트 logout은 생성기의 onLogout과 겹치지 않는다(Props 멤버 하나, 콜백 하나)
package react

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

func TestGenerateLogoutEvent(t *testing.T) {
	in := sampleInput(t)
	c := in.Site.Components["post-view"]
	c.Events = map[string]*stml.Schema{"logout": c.Events["delete"]}
	c.EventOrder = []string{"logout"}
	p := pageByName(in.Site, "post-detail")
	elementNamed(p.Elements, "post-view").Out = obj(ent("logout", ref("del")))
	files, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	contracts := string(files["src/stml/contracts.ts"])
	view := contracts[strings.Index(contracts, "export type PostViewProps"):]
	view = view[:strings.Index(view, "};")]
	if n := strings.Count(view, "onLogout?"); n != 1 || !strings.Contains(view, "onLogout?: (value: { reason?: string }) => void;") {
		t.Errorf("PostViewProps has %d onLogout members:\n%s", n, view)
	}
	page := string(files["src/pages/PostDetailPage.tsx"])
	if !strings.Contains(page, `<PostView post={post} onLogout={(v) => deletePostMutation.mutate(v)} />`) {
		t.Errorf("PostDetailPage:\n%s", page)
	}
}
