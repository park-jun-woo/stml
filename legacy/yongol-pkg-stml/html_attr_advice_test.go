//ff:func feature=stml type=test control=iteration dimension=1
//ff:what htmlAttrAdvice — 허용되지 않은 HTML 속성마다 그 결정이 속할 곳(style.css·label·data-action·OpenAPI)을 조언한다
package stml

import (
	"strings"
	"testing"
)

func TestHtmlAttrAdvice(t *testing.T) {
	cases := []struct {
		name, prefix string
	}{
		{"style", "Look is decided in style.css"},
		{"id", "DOM ids"},
		{"for", "DOM ids"},
		{"aria-label", "DOM ids"},
		{"onclick", "Event handlers"},
		{"required", "Input constraints"},
		{"min", "Input constraints"},
		{"max", "Input constraints"},
		{"minlength", "Input constraints"},
		{"maxlength", "Input constraints"},
		{"pattern", "Input constraints"},
		{"step", "Input constraints"},
		{"width", "Remove it"},
	}
	for _, c := range cases {
		if got := htmlAttrAdvice(c.name); !strings.HasPrefix(got, c.prefix) {
			t.Errorf("%s: advice %q, want prefix %q", c.name, got, c.prefix)
		}
	}
}
