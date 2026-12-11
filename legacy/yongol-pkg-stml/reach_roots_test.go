//ff:func feature=stml type=test control=iteration dimension=1
//ff:what reachRoots — 메뉴, 색인, data-entry 블록, "/" 경로, 동적 그룹 링크, 레이아웃 이동이 뿌리이고 숨긴 페이지·링크로만 가는 페이지는 아니다
package stml

import (
	"slices"
	"testing"
)

func TestReachRoots(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"menu.html":        `<main></main>`,
		"idx.html":         `<main></main>`,
		"login.html":       `<main></main>`,
		"root.html":        `<main data-route="/"></main>`,
		"board.html":       `<main data-route="/boards/:BoardID"><section data-fetch="GetBoard" data-param-id="route.BoardID"></section></main>`,
		"help.html":        `<main></main>`,
		"hidden.html":      `<main></main>`,
		"layouts/app.html": `<main><a data-link="help">H</a><slot data-outlet></slot></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="menu">Menu</li>
<li data-page="idx" data-index data-menu="false">Index</li>
<li data-page="hidden" data-menu="false">Hidden</li>
<li>Boards<ul data-fetch="ListBoards" data-each="boards" data-link="board" data-link-params="item.id -> BoardID" data-label-field="name"></ul></li>
</ul></nav>
<nav data-sitemap data-entry><ul><li data-page="login" data-menu="false">Login</li></ul></nav>`,
	}))
	var names []string
	for _, p := range reachRoots(site) {
		names = append(names, p.Name)
	}
	for _, want := range []string{"menu", "idx", "login", "root", "board", "help"} {
		if !slices.Contains(names, want) {
			t.Errorf("%s is not a root: %v", want, names)
		}
	}
	if slices.Contains(names, "hidden") {
		t.Errorf("hidden is a root: %v", names)
	}
}
