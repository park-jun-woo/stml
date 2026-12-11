//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml02AttrHost — hosts 표의 모든 속성을 맞는 자리(진단 없음)와 틀린 자리(속성 위치에 진단)에 놓아 본다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStml02AttrHost(t *testing.T) {
	const page, layout = "a.html", "layouts/app.html"
	// Each row puts snip on line 2 of a <main> page (or layout). tag is the
	// element the attribute name sits on when it is misplaced; "" when the
	// snippet is a right place and nothing is reported.
	rows := []struct {
		name, file, snip, tag string
	}{
		{"data-invalidates", page, `<form data-action="A" data-invalidates="B"></form>`, ""},
		{"data-invalidates", page, `<form data-invalidates="B"></form>`, "form"},
		{"data-capture", page, `<form data-action="Login" data-capture="token -> auth.token"></form>`, ""},
		{"data-capture", page, `<form data-capture="token -> auth.token"></form>`, "form"},
		{"data-prefill", page, `<form data-action="A" data-prefill="G"></form>`, ""},
		{"data-prefill", page, `<form data-prefill="G"></form>`, "form"},
		{"data-enabled-when", page, `<button data-action="A" data-enabled-when="ready">x</button>`, ""},
		{"data-enabled-when", page, `<button data-enabled-when="ready">x</button>`, "button"},
		{"data-enabled-when", page, `<form data-action="A"><input data-field="x" data-enabled-when="ready"></form>`, ""},
		{"data-allowed", page, `<button data-action="A" data-allowed="can_edit">x</button>`, ""},
		{"data-allowed", page, `<button data-allowed="can_edit">x</button>`, "button"},
		{"data-reauth", page, `<form data-action="A" data-reauth></form>`, ""},
		{"data-reauth", page, `<form data-reauth></form>`, "form"},
		{"data-trigger", page, `<form data-action="A" data-trigger="load"></form>`, ""},
		{"data-trigger", page, `<form data-trigger="load"></form>`, "form"},
		{"data-strip-query", page, `<form data-action="A" data-strip-query="token"></form>`, ""},
		{"data-strip-query", page, `<form data-strip-query="token"></form>`, "form"},
		{"data-redirect", page, `<form data-action="A" data-redirect="/x"></form>`, ""},
		{"data-redirect", page, `<form data-action="A"><template data-outcome="*" data-redirect="/x"></template></form>`, ""},
		{"data-redirect", page, `<p data-redirect="/x">x</p>`, "p"},
		{"data-carry", page, `<form data-action="A" data-redirect="b" data-carry="id"></form>`, ""},
		{"data-carry", page, `<form data-action="A"><template data-outcome="*" data-redirect="b" data-carry="id"></template></form>`, ""},
		{"data-carry", page, `<p data-carry="id">x</p>`, "p"},
		{"data-redirect-params", page, `<form data-action="A" data-redirect="b" data-redirect-params="id"></form>`, ""},
		{"data-redirect-params", page, `<form data-action="A" data-redirect-params="id"></form>`, "form"},
		{"data-confirm", page, `<button data-action="A" data-confirm="Sure?">x</button>`, ""},
		{"data-confirm", page, `<form data-action="A"><dialog data-confirm>Sure?</dialog></form>`, ""},
		{"data-confirm", page, `<p data-confirm="Sure?">x</p>`, "p"},
		{"data-match", page, `<form data-action="A"><dialog data-confirm="type-match" data-match="name">x</dialog></form>`, ""},
		{"data-match", page, `<form data-action="A"><dialog data-match="name">x</dialog></form>`, "dialog"},
		{"data-match", page, `<button data-action="A" data-confirm="Sure?" data-match="name">x</button>`, "button"},
		{"data-for", page, `<search data-for="L"></search>`, ""},
		{"data-for", page, `<section data-for="L"></section>`, "section"},
		{"data-param", page, `<search data-for="L"><input data-param="q"></search>`, ""},
		{"data-param", page, `<search data-for="L"><select data-param="q"></select></search>`, ""},
		{"data-param", page, `<search data-for="L"><p data-param="q">x</p></search>`, "p"},
		{"data-sort-key", page, `<table data-fetch="L"><tr><th data-sort-key="name">N</th></tr></table>`, ""},
		{"data-sort-key", page, `<table data-fetch="L"><tr><td data-sort-key="name">N</td></tr></table>`, "td"},
		{"data-default-sort", page, `<section data-fetch="L" data-default-sort="name asc"></section>`, ""},
		{"data-default-sort", page, `<section data-default-sort="name asc"></section>`, "section"},
		{"data-format", page, `<section data-fetch="L"><span data-bind="at" data-format="date"></span></section>`, ""},
		{"data-format", page, `<span data-format="date"></span>`, "span"},
		{"data-options", page, `<form data-action="A"><select data-field="unit" data-options="L"></select></form>`, ""},
		{"data-options", page, `<form data-action="A"><input data-field="unit" data-options="L"></form>`, "input"},
		{"data-options", page, `<form data-action="A"><select data-options="L"></select></form>`, "select"},
		{"data-option-value", page, `<form data-action="A"><select data-field="u" data-options="L" data-option-value="id"></select></form>`, ""},
		{"data-option-value", page, `<form data-action="A"><select data-field="u" data-option-value="id"></select></form>`, "select"},
		{"data-option-label", page, `<form data-action="A"><select data-field="u" data-options="L" data-option-label="name"></select></form>`, ""},
		{"data-option-label", page, `<form data-action="A"><select data-field="u" data-option-label="name"></select></form>`, "select"},
		{"data-min", page, `<form data-action="A"><fieldset data-field="xs" data-min="1"></fieldset></form>`, ""},
		{"data-min", page, `<form data-action="A"><input data-field="x" data-min="1"></form>`, "input"},
		{"data-min", page, `<form data-action="A"><fieldset data-min="1"></fieldset></form>`, "fieldset"},
		{"data-max", page, `<form data-action="A"><fieldset data-field="xs" data-max="3"></fieldset></form>`, ""},
		{"data-max", page, `<form data-action="A"><textarea data-field="x" data-max="3"></textarea></form>`, "textarea"},
		{"data-outcome", page, `<form data-action="A"><template data-outcome="*" data-redirect="/x"></template></form>`, ""},
		{"data-outcome", page, `<form data-action="A"><section data-outcome="*"></section></form>`, "section"},
		{"data-link-params", page, `<a data-link="b" data-link-params="route.id">b</a>`, ""},
		{"data-link-params", page, `<a data-link-params="route.id">b</a>`, "a"},
		{"data-link-query", page, `<a data-link="b" data-link-query="'x' -> q">b</a>`, ""},
		{"data-link-query", page, `<a data-link-query="'x' -> q">b</a>`, "a"},
		{"data-error-field", page, `<form data-action="A"><p data-on-error data-error-field="x">E</p></form>`, ""},
		{"data-error-field", page, `<form data-action="A"><p data-error-field="x">E</p></form>`, "p"},
		{"data-treat-as", page, `<form data-action="A"><p data-on-error="404" data-treat-as="success">E</p></form>`, ""},
		{"data-treat-as", page, `<form data-action="A"><p data-treat-as="success">E</p></form>`, "p"},
		{"data-props", page, `<section data-component="Chart" data-props="rows <- route.id"></section>`, ""},
		{"data-props", page, `<section data-props="rows <- route.id"></section>`, "section"},
		{"data-emit", page, `<form data-action="A"><section data-component="Pick" data-emit="change -> value"></section></form>`, ""},
		{"data-emit", page, `<form data-action="A"><section data-emit="change -> value"></section></form>`, "section"},
		{"data-uses", page, `<section data-component="Chart" data-uses="ListA"></section>`, ""},
		{"data-uses", page, `<section data-uses="ListA"></section>`, "section"},
		{"data-reason", page, `<section data-component="Chart" data-reason="canvas"></section>`, ""},
		{"data-reason", page, `<section data-reason="canvas"></section>`, "section"},
		{"data-confirm-input", page, `<form data-action="A"><dialog data-confirm="type-match" data-match="name"><input data-confirm-input></dialog></form>`, ""},
		{"data-confirm-input", page, `<form data-action="A"><dialog data-confirm="type-match" data-match="name"><p data-confirm-input>x</p></dialog></form>`, "p"},
		{"data-outlet", layout, `<slot data-outlet></slot>`, ""},
		{"data-outlet", layout, `<section data-outlet></section>`, "section"},
		{"data-nav", layout, `<a data-nav="home">Home</a>`, ""},
		{"data-nav", layout, `<p data-nav="home">Home</p>`, "p"},
		{"data-field", page, `<form data-action="A"><input data-field="x"><select data-field="y"></select><textarea data-field="z"></textarea><fieldset data-field="w"></fieldset><section data-component="Pick" data-field="v"></section></form>`, ""},
		{"data-field", page, `<form data-action="A"><p data-field="x">x</p></form>`, "p"},
		{"data-bind", page, `<section data-fetch="L"><span data-bind="x"></span></section>`, ""},
		{"data-bind", page, `<section data-fetch="L"><input data-bind="x"></section>`, "input"},
		{"data-bind", page, `<section data-fetch="L"><hr data-bind="x"></section>`, "hr"},
	}
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.name] = true
		site, _ := checkSite(t, map[string]string{r.file: "<main>\n  " + r.snip + "\n</main>\n"})
		var got, want []string
		for _, f := range stml02AttrHost(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if r.tag != "" {
			want = []string{fmt.Sprintf("%s:2:%d %s belongs on %s, not on <%s>", filepath.Base(r.file), strings.Index(r.snip, " "+r.name)+4, r.name, hosts[r.name].what, r.tag)}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s %s:\n got %q\nwant %q", r.name, r.snip, got, want)
		}
	}
	if len(seen) != len(hosts) {
		t.Errorf("rows cover %d of the %d hosts attributes", len(seen), len(hosts))
	}
}
