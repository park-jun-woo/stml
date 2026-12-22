//ff:func feature=stml type=test control=sequence
//ff:what ParseDir — 페이지·레이아웃·사이트맵·계약을 읽어 모델(경로 기본값, 레이아웃·접근 상속, 첫 화면, 요소 종류, 블록, 계약 순서)을 채운다
package stml

import (
	"testing"
)

func TestParseDir(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"home.html":                 `<main><section data-fetch="ListPosts" data-in='{q: ctx["query"]["q"]}' data-out='ctx["posts"]'></section></main>`,
		"post.html":                 `<main data-route="/posts/:PostID" data-access="public"></main>`,
		"layouts/app.html":          `<div><nav data-component="side-menu" data-nav></nav><slot data-outlet></slot></div>`,
		"sitemap.html":              `<nav data-sitemap data-layout="app" data-access="auth"><ul><li data-page="home" data-index>Home</li><li>Posts <ul><li data-page="post">Post</li></ul></li></ul></nav>`,
		"components/side-menu.yaml": "props:\n  items: {type: array}\n  title: {type: string}\nrequired: [items]\nevents:\n  pick: {type: object}\n",
		"components/side-menu.tsx":  "export function SideMenu() { return null }\n",
	})
	site, diags := ParseDir(dir)
	if len(diags) != 0 {
		t.Fatalf("diags: %v", diags)
	}
	home, post := site.Pages[0], site.Pages[1]
	if home.Name != "home" || home.Route != "/home" || home.Layout != "app" || home.Access != "auth" {
		t.Errorf("home: %+v", home)
	}
	if post.Route != "/posts/:PostID" || post.Access != "public" || post.Layout != "app" {
		t.Errorf("post: %+v", post)
	}
	if site.HomeIndex != "home" || len(site.Sitemap.Blocks) != 1 || len(site.Sitemap.Blocks[0].Items) != 2 {
		t.Errorf("sitemap: index %q, %+v", site.HomeIndex, site.Sitemap)
	}
	fetch := home.Elements[1]
	if fetch.Kind != KindFetch || fetch.Name != "ListPosts" || fetch.In == nil || fetch.Out == nil || fetch.Out.Whole == nil {
		t.Errorf("fetch: %+v", fetch)
	}
	menu := site.Components["side-menu"]
	if menu == nil || menu.TSX == "" || len(menu.PropOrder) != 2 || menu.PropOrder[0] != "items" || len(menu.Required) != 1 || len(menu.EventOrder) != 1 {
		t.Errorf("contract: %+v", menu)
	}
	if lay := site.Layouts[0]; lay.Name != "app" || !lay.Elements[1].Nav {
		t.Errorf("layout: %+v", lay)
	}
}
