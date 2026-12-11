//ff:func feature=stml type=test control=sequence
//ff:what derivedSegments — fetch·options의 route.*는 필수로 먼저(문서 순서), action만 읽는 것은 선택으로 뒤에, 한 이름은 한 번
package stml

import (
	"slices"
	"testing"
)

func TestDerivedSegments(t *testing.T) {
	src := `<main>` +
		`<section data-fetch="GetA" data-param-a="route.A" data-param-q="query.q">` +
		`<button data-action="DelX" data-param-x="route.X" data-param-a="route.A">x</button></section>` +
		`<form data-action="Create"><select data-field="b" data-options="ListB" data-param-b="route.B"></select>` +
		`<button type="submit">s</button></form>` +
		`<form data-action="Up" data-param-y="route.Y" data-param-x="route.X"><button type="submit">s</button></form>` +
		`</main>`
	p, diags := ParsePage("p.html", []byte(src))
	if len(diags) > 0 {
		t.Fatalf("parse: %v", diags)
	}
	want := []RouteSegment{{Name: "A"}, {Name: "B"}, {Name: "X", Optional: true}, {Name: "Y", Optional: true}}
	if got := derivedSegments(p); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := derivedSegments(&Page{Name: "empty"}); got != nil {
		t.Errorf("empty page: got %+v", got)
	}
}
