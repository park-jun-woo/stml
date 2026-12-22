//ff:func feature=react type=test-helper control=sequence
//ff:what samplePages — 시험 사이트 페이지들(이름 순): 로그인, 글 목록·쓰기, 글 보기·지우기, 쓴 뒤 화면, 프로필(본문 없는 action 포함)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// samplePages builds the sample pages, sorted by name as ParseDir sorts them.
func samplePages() []*stml.Page {
	const (
		layout    = stml.KindLayout
		fetch     = stml.KindFetch
		action    = stml.KindAction
		component = stml.KindComponent
	)
	login := elem("main", layout, "", nil, nil,
		elem("section", action, "Login", whole("login"),
			obj(ent("access_token", ref("session", "access_token")), ent("refresh_token", ref("session", "refresh_token"))),
			elem("div", component, "login-form", nil, obj(ent("submit", ref("login"))))))
	login.Children[0].Redirect = &stml.Ref{Name: "post-list"}

	listView := elem("div", component, "post-list", obj(ent("posts", ref("posts"))), obj(ent("search", ref("query", "q"))))
	listView.Links = []stml.Ref{{Name: "post-detail"}}
	create := elem("div", action, "CreatePost",
		obj(ent("title", ref("new-post", "title")), ent("body", ref("new-post", "body"))),
		obj(ent("id", ref("carry", "created-id"))),
		elem("div", component, "post-form", nil, obj(ent("submit", ref("new-post")))))
	create.Invalidates = []stml.Ref{{Name: "ListPosts"}}
	create.Redirect = &stml.Ref{Name: "post-created"}
	list := elem("section", layout, "", nil, nil,
		elem("div", fetch, "ListPosts", obj(ent("q", ref("query", "q")), ent("limit", lit("20")), ent("page", ref("query", "page")), ent("draft", ref("query", "draft"))), obj(ent("items", ref("posts"))), listView),
		create)
	list.Class = []string{"page", "posts"}

	remove := elem("div", action, "DeletePost", obj(ent("id", ref("route", "PostID")), ent("reason", ref("del", "reason"))), nil)
	remove.Invalidates = []stml.Ref{{Name: "ListPosts"}}
	remove.Redirect = &stml.Ref{Name: "post-list"}
	detail := elem("article", layout, "", nil, nil,
		elem("div", fetch, "GetPost", obj(ent("id", ref("route", "PostID"))), whole("post"),
			elem("div", component, "post-view", obj(ent("post", ref("post"))), obj(ent("delete", ref("del"))))),
		remove)

	created := elem("section", layout, "", nil, nil,
		elem("div", component, "notice", obj(ent("message", ref("carry", "created-id"))), nil))

	// ListUserPosts reads ctx["me"], which GetMe (later in the document) writes.
	profile := elem("section", layout, "", nil, nil,
		elem("div", fetch, "ListUserPosts", obj(ent("id", ref("me", "id"))), obj(ent("items", ref("my-posts"))),
			elem("div", component, "post-list", obj(ent("posts", ref("my-posts"))), nil)),
		elem("div", fetch, "GetMe", nil, whole("me"),
			elem("div", component, "profile-card", obj(
				ent("me", ref("me")),
				ent("greeting", lit(`"hello"`)),
				ent("user-id", ref("current-claim", "sub")),
				ent("title", ref("env", "APP_TITLE"))), nil)),
		// RevokeSessions has no body: the revoke event only runs it.
		elem("div", action, "RevokeSessions", whole("revoke"), nil,
			elem("div", component, "revoke-button", nil, obj(ent("revoke", ref("revoke"))))))

	return []*stml.Page{
		page("login", "/login", "", "guest", nil, login),
		page("post-created", "/posts/created", "main", "auth", nil, created),
		page("post-detail", "/posts/:PostID", "main", "auth", nil, detail),
		page("post-list", "/posts", "main", "auth", nil, list),
		page("profile", "/profile", "main", "auth", []string{"admin", "member"}, profile),
	}
}
