//ff:func feature=stml type=test control=iteration dimension=1
//ff:what vocabulary — 페이지·레이아웃 data-* 어휘 표의 읽기 함수마다 바른 값을 읽어 Element 필드에 채우고, 표의 모든 항목을 시험한다
package stml

import (
	"testing"
)

func TestVocabulary(t *testing.T) {
	cases := []struct {
		name, value string
		layout      bool
		ok          func(e *Element) bool
	}{
		{"data-route", "/a/:Id", false, func(e *Element) bool { return e.Route.Name == "/a/:Id" }},
		{"data-layout", "app", false, func(e *Element) bool { return e.Layout.Name == "app" }},
		{"data-access", "auth", false, func(e *Element) bool { return e.Access.Kind == "auth" }},
		{"data-roles", "admin,staff", false, func(e *Element) bool { return len(e.Roles) == 2 }},
		{"data-feature", "billing", false, func(e *Element) bool { return e.Features[0].Name == "billing" }},
		{"data-contract", "Board", false, func(e *Element) bool { return e.Contract.Name == "Board" }},
		{"data-fetch", "ListA", false, func(e *Element) bool { return e.Fetch.Name == "ListA" }},
		{"data-default-sort", "name asc", false, func(e *Element) bool { return e.DefaultSort.Key.Name == "name" }},
		{"data-each", "items", false, func(e *Element) bool { return e.Each.Name == "items" }},
		{"data-bind", "owner.name", false, func(e *Element) bool { return e.Bind.Name == "owner.name" }},
		{"data-format", "money", false, func(e *Element) bool { return e.Format.Name == "money" }},
		{"data-state", "done", false, func(e *Element) bool { return e.State.Expr != nil }},
		{"data-allowed", "canEdit", false, func(e *Element) bool { return e.Allowed.Name == "canEdit" }},
		{"data-for", "ListA", false, func(e *Element) bool { return e.SearchFor.Name == "ListA" }},
		{"data-param", "q", false, func(e *Element) bool { return e.QueryParam.Name == "q" }},
		{"data-sort-key", "name", false, func(e *Element) bool { return e.SortKey.Name == "name" }},
		{"data-link-query", "item.id -> id", false, func(e *Element) bool { return e.LinkQuery[0].To.Name == "id" }},
		{"data-action", "CreateA", false, func(e *Element) bool { return e.Action.Name == "CreateA" }},
		{"data-field", "name", false, func(e *Element) bool { return e.Field.Name == "name" }},
		{"data-min", "1", false, func(e *Element) bool { return e.Repeat.Min == 1 }},
		{"data-max", "2", false, func(e *Element) bool { return e.Repeat.Max == 2 }},
		{"data-options", "ListB", false, func(e *Element) bool { return e.Options.Name == "ListB" }},
		{"data-option-value", "id", false, func(e *Element) bool { return e.OptionValue.Name == "id" }},
		{"data-option-label", "name", false, func(e *Element) bool { return e.OptionLabel.Name == "name" }},
		{"data-invalidates", "ListA", false, func(e *Element) bool { return e.Invalidates[0].Name == "ListA" }},
		{"data-redirect", "/home", false, func(e *Element) bool { return e.Redirect.Name == "/home" }},
		{"data-redirect-params", "route.Id", false, func(e *Element) bool { return e.RedirectParams[0].From.Name == "Id" }},
		{"data-capture", "token -> auth.token", false, func(e *Element) bool { return e.Captures[0].Sink.Name == "auth.token" }},
		{"data-prefill", "GetA", false, func(e *Element) bool { return e.Prefill.Name == "GetA" }},
		{"data-enabled-when", "ok", false, func(e *Element) bool { return e.EnabledWhen.Expr != nil }},
		{"data-confirm", "Sure?", false, func(e *Element) bool { return e.Confirm.Message == "Sure?" }},
		{"data-match", "route.Id", false, func(e *Element) bool { return e.Match.Kind == SourceRoute }},
		{"data-confirm-input", "", false, func(e *Element) bool { return e.ConfirmInput }},
		{"data-reauth", "", false, func(e *Element) bool { return e.Reauth }},
		{"data-trigger", "load", false, func(e *Element) bool { return e.Trigger.Name == "load" }},
		{"data-strip-query", "q", false, func(e *Element) bool { return e.StripQuery[0].Name == "q" }},
		{"data-on-error", "409", false, func(e *Element) bool { return e.OnError.Matches[0].Status == 409 }},
		{"data-error-field", "email", false, func(e *Element) bool { return e.ErrorField.Name == "email" }},
		{"data-treat-as", "success", false, func(e *Element) bool { return e.TreatAs.Name == "success" }},
		{"data-on-success", "", false, func(e *Element) bool { return e.OnSuccess }},
		{"data-outcome", "*", false, func(e *Element) bool { return e.Outcome.Default }},
		{"data-carry", "id", false, func(e *Element) bool { return e.Carry[0].Name == "id" }},
		{"data-link", "home", true, func(e *Element) bool { return e.Link.Name == "home" }},
		{"data-link-params", "item.id", false, func(e *Element) bool { return e.LinkParams[0].From.Kind == SourceItem }},
		{"data-component", "Chart", true, func(e *Element) bool { return e.Component.Name == "Chart" }},
		{"data-props", "title <- 'x'", false, func(e *Element) bool { return e.Props[0].To.Name == "title" }},
		{"data-emit", "change -> name", false, func(e *Element) bool { return e.Emit[0].From.Kind == SourceEvent }},
		{"data-uses", "ListA", false, func(e *Element) bool { return e.Uses[0].Name == "ListA" }},
		{"data-reason", "chart", false, func(e *Element) bool { return e.Reason == "chart" }},
		{"data-outlet", "", true, func(e *Element) bool { return e.Outlet }},
		{"data-nav", "/home", true, func(e *Element) bool { return e.Nav.Name == "/home" }},
		{"data-logout", "Logout", true, func(e *Element) bool { return e.Logout.Name == "Logout" }},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		src := []byte(`<main ` + c.name + `="` + c.value + `">x</main>`)
		p, ds := ParsePage("p.html", src)
		els := p.Elements
		if c.layout {
			l, lds := ParseLayout("app.html", src)
			els, ds = l.Elements, lds
		}
		if len(ds) != 0 || !c.ok(els[0]) {
			t.Errorf("%s=%q: diags %v", c.name, c.value, ds)
		}
		seen[c.name] = true
	}
	for name := range vocabulary {
		if !seen[name] {
			t.Errorf("%s is not tested", name)
		}
	}
}
