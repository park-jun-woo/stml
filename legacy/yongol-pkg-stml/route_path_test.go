//ff:func feature=stml type=test control=iteration dimension=1
//ff:what RoutePath — data-route 우선, 없으면 레거시 유도(/<이름>, -detail → 복수형 부모, 필수 마디 뒤 선택 마디); 레거시 RoutePaths와 대조한 표
package stml

import "testing"

func TestRoutePath(t *testing.T) {
	// Every row was run through the legacy parser's RoutePaths
	// (~/.clari/repos/geul/repos/yongol pkg/parser/stml) with the same HTML.
	// legacy is "" where both agree, else what the legacy rule gives.
	rows := []struct {
		name, html, want, legacy string
	}{
		{"login", `<main><h1>Login</h1></main>`, "/login", ""},
		{"login", `<main data-route="/sign-in"><section data-fetch="GetA" data-param-a="route.A"><p data-bind="x"></p></section></main>`, "/sign-in", ""},
		{"workflow-detail", `<main><section data-fetch="GetWorkflow" data-param-id="route.id"><h1 data-bind="name"></h1></section></main>`, "/workflows/:id", ""},
		{"workflow-detail", `<main><h1>W</h1></main>`, "/workflows", ""},
		{"box-detail", `<main><h1>B</h1></main>`, "/boxes", ""},
		{"church-detail", `<main><h1>B</h1></main>`, "/churches", ""},
		{"bus-detail", `<main><h1>B</h1></main>`, "/buses", ""},
		{"dish-detail", `<main><h1>B</h1></main>`, "/dishes", ""},
		{"quiz-detail", `<main><h1>B</h1></main>`, "/quizes", ""},
		{"detail", `<main><h1>B</h1></main>`, "/detail", ""},
		{"unit-info", `<main><section data-fetch="GetUnit" data-param-building-id="route.BuildingID" data-param-unit-id="route.UnitID"><h1 data-bind="name"></h1></section><form data-action="DeleteUnitPhoto" data-param-photo-id="route.PhotoID"><button type="submit">x</button></form></main>`, "/unit-info/:BuildingID/:UnitID/:PhotoID?", ""},
		{"webhooks", `<main><form data-action="DeleteWebhook" data-param-id="route.id"><button type="submit">x</button></form></main>`, "/webhooks/:id?", ""},
		{"nested", `<main><section data-fetch="GetA" data-param-a="route.A"><section data-fetch="GetB" data-param-b="route.B"><p data-bind="x"></p></section></section><section data-fetch="GetC" data-param-c="route.C"><p data-bind="y"></p></section></main>`, "/nested/:A/:B/:C", ""},
		// Optional segments in document order; legacy put actions outside
		// every fetch before actions inside one.
		{"order", `<main><section data-fetch="GetA"><p data-bind="x"></p><button data-action="DelA" data-param-x="route.X">x</button></section><form data-action="Up" data-param-y="route.Y"><button type="submit">s</button></form></main>`, "/order/:X?/:Y?", "/order/:Y?/:X?"},
		{"promote", `<main><form data-action="Up" data-param-id="route.id"><button type="submit">s</button></form><section data-fetch="Get" data-param-id="route.id"><p data-bind="x"></p></section></main>`, "/promote/:id", ""},
		// data-options params are required here; legacy did not read them.
		{"options", `<main><form data-action="Create"><select data-field="kind" data-options="ListKinds" data-param-org="route.Org" data-option-value="id" data-option-label="name"></select><button type="submit">s</button></form></main>`, "/options/:Org", "/options"},
		{"each-action", `<main><section data-fetch="ListA"><ul data-each="items"><li><button data-action="Del" data-param-id="item.id" data-param-o="route.O">x</button></li></ul></section></main>`, "/each-action/:O?", ""},
		{"link-only", `<main><a data-link="login" data-link-params="route.id -> id">x</a></main>`, "/link-only", ""},
		{"kinds", `<main><section data-fetch="ListA" data-param-q="query.q" data-param-l="'x'" data-param-m="me.id" data-param-r="route.R"><p data-bind="x"></p></section></main>`, "/kinds/:R", ""},
		{"case-detail", `<main><section data-fetch="GetCase" data-param-case-id="route.CaseID" data-param-id="route.caseID"><p data-bind="x"></p></section></main>`, "/cases/:CaseID/:caseID", ""},
	}
	for _, r := range rows {
		p, diags := ParsePage(r.name+".html", []byte(r.html))
		if len(diags) > 0 {
			t.Fatalf("%s: parse: %v", r.name, diags)
		}
		if got := RoutePath(p); got != r.want {
			t.Errorf("%s %s: got %s, want %s", r.name, r.html, got, r.want)
		}
	}
	if got := RoutePath(&Page{Name: "empty"}); got != "/empty" {
		t.Errorf("page without root: got %s", got)
	}
}
