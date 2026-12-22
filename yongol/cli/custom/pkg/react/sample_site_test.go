//ff:func feature=react type=test-helper control=sequence
//ff:what sampleInput — 시험 사이트 전체 입력(페이지, main 레이아웃, 사이트맵, 계약, 공유 모듈, op, 인증 설정)
package react

import (
	"testing"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// sampleInput builds the hand-made sample site and its generator input.
// The component files go to a temporary directory.
func sampleInput(t *testing.T) Input {
	t.Helper()
	nav := elem("div", stml.KindComponent, "app-nav", nil, nil)
	nav.Nav = true
	nav.Logout = &stml.Ref{Name: "Logout"}
	outlet := elem("main", stml.KindLayout, "", nil, nil, elem("slot", stml.KindOutlet, "", nil, nil))
	outlet.Class = []string{"content"}
	root := elem("div", stml.KindLayout, "", nil, nil, elem("header", stml.KindLayout, "", nil, nil, nav), outlet)
	root.Class = []string{"shell"}
	main := &stml.Layout{Name: "main", Root: root, Elements: flatten(root)}

	sitemap := &stml.Sitemap{Blocks: []*stml.SitemapBlock{
		{Layout: "main", Access: "auth", Items: []*stml.SitemapItem{
			{Label: "Posts", Page: "post-list", Index: true, Menu: true, Icon: "list"},
			{Label: "Profile", Page: "profile", Menu: true},
			{Label: "Detail", Page: "post-detail", Menu: false},
			{Label: "Help", Href: "https://example.com/help", Menu: true},
			{Label: "More", Menu: true, Roles: []string{"admin"}, Children: []*stml.SitemapItem{
				{Label: "Created", Page: "post-created", Menu: true},
			}},
		}},
		{Entry: true, Access: "guest", Items: []*stml.SitemapItem{
			{Label: "Sign in", Page: "login", Index: true, Menu: true},
		}},
	}}

	dir := t.TempDir()
	site := &stml.Site{
		Pages:      samplePages(),
		Layouts:    []*stml.Layout{main},
		Sitemap:    sitemap,
		Components: sampleContracts(t, dir),
		Shared:     []string{sampleShared(t, dir)},
		EntryIndex: "login",
		HomeIndex:  "post-list",
	}
	return Input{
		Site:    site,
		Ops:     sampleOps(),
		OpenAPI: []byte(sampleOpenAPIDoc),
		Name:    "sample-app",
		Auth:    Auth{TokenField: "access_token", RefreshField: "refresh_token", RefreshOp: "Refresh", Store: "localStorage", RoleField: "role"},
		Style:   []byte(".shell { display: grid; }\n"),
	}
}
