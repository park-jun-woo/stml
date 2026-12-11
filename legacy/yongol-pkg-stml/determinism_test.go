//ff:func feature=stml type=test control=iteration dimension=1
//ff:what determinism — 같은 입력을 여러 번·파일을 다른 순서로 쓴 디렉터리에서 파싱·검사해도 모델(JSON)과 진단이 같은가
package stml

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDeterminism parses and checks one site many times, each time from a
// fresh directory whose files were written in a different order, and
// expects the same model (encoding/json, directory replaced by "<dir>") and
// the same diagnostics, before and after Check. The site carries
// diagnostics from several rules and files so their order is exercised.
func TestDeterminism(t *testing.T) {
	files := []struct{ name, body string }{
		{"a-list.html", `<main data-layout="app"><section data-fetch="ListA" data-param-q="query.q"><ul data-each="items"><li data-link="a-detail" data-link-params="item.id"><span data-bind="name"></span></li></ul></section></main>`},
		{"a-detail.html", `<main data-layout="app"><section data-fetch="GetA" data-param-id="route.AID"><h1 data-bind="name"></h1><p data-state="ListZ.empty">없음</p><form data-action="UpdateA" data-param-id="route.AID" data-redirect="a-list"><input data-field="name"><button type="submit">저장</button></form></section></main>`},
		{"b-form.html", `<main><form data-action="CreateB"><fieldset data-field="lines" data-min="1"><input data-field="qty"></fieldset><input data-field="name"><button type="submit">x</button></form><form data-action="UpdateB"><input data-field="name"><button type="submit">y</button></form></main>`},
		{"c-bad.html", `<main><ul data-each="items"><li data-bind="x"></li></ul><button data-action="DoC" data-link="a-list">x</button><a data-link="nowhere">y</a></main>`},
		{"d-two.html", `<header data-layout="app">h</header><main><b>x</b></main>`},
		{"layouts/app.html", `<div><nav><a data-nav="a-list">목록</a></nav><button data-logout="Logout">out</button><button data-logout>again</button><slot data-outlet></slot></div>`},
		{"layouts/bare.html", `<div><p>no outlet</p></div>`},
		{"components/Chart.tsx", `export default function Chart() { return null }`},
		{"sitemap.html", `<nav data-sitemap data-layout="app"><ul><li data-page="a-list" data-index>목록<ul><li data-page="a-detail" data-menu="false">상세</li></ul></li><li data-page="missing">없음</li></ul></nav>`},
		{"stray/x.html", `<main></main>`},
	}
	run := func(order []int) (string, string) {
		dir := t.TempDir()
		for _, i := range order {
			path := filepath.Join(dir, files[i].name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(files[i].body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		site, diags := ParseDir(dir)
		before, err := json.Marshal(site)
		if err != nil {
			t.Fatal(err)
		}
		diags = append(diags, Check(site)...)
		after, _ := json.Marshal(site)
		if string(before) != string(after) {
			t.Errorf("Check changed the model")
		}
		var lines []string
		for _, d := range diags {
			lines = append(lines, d.String())
		}
		return strings.ReplaceAll(string(after), dir, "<dir>"), strings.ReplaceAll(strings.Join(lines, "\n"), dir, "<dir>")
	}
	n := len(files)
	forward := make([]int, n)
	for i := range forward {
		forward[i] = i
	}
	wantModel, wantDiags := run(forward)
	if wantDiags == "" {
		t.Fatal("the site must carry diagnostics")
	}
	for round := 1; round < 20; round++ {
		order := make([]int, n)
		for i := range order {
			order[i] = (i*7 + round*3) % n
		}
		if round%2 == 1 {
			order[0], order[n-1] = order[n-1], order[0]
		}
		model, diags := run(order)
		if model != wantModel {
			t.Errorf("round %d (order %v): model differs", round, order)
		}
		if diags != wantDiags {
			t.Errorf("round %d (order %v): diagnostics differ:\n%s\nwant:\n%s", round, order, diags, wantDiags)
		}
	}
}
