//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isChoice — 라디오와 value 있는 체크박스만 선택지, value 없는 체크박스·다른 type·type 없음·input 아닌 요소는 아님
package stml

import "testing"

func TestIsChoice(t *testing.T) {
	rows := []struct {
		html string
		want bool
	}{
		{`<input type="radio" data-field="k">`, true},
		{`<input type="checkbox" data-field="k" value="a">`, true},
		{`<input type="checkbox" data-field="k">`, false},
		{`<input type="text" data-field="k" value="a">`, false},
		{`<input data-field="k" value="a">`, false},
		{`<output type="radio"></output>`, false},
	}
	for _, r := range rows {
		top, _ := parseTree("a.html", []byte(r.html))
		if got := isChoice(top[0].Element); got != r.want {
			t.Errorf("isChoice(%s) = %v, want %v", r.html, got, r.want)
		}
	}
}
