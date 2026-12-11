//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml32IslandUses — 같은 아일랜드가 처음과 다른 data-uses 집합을 선언하면 그 자리에 진단하고, 순서만 다른 것은 같다고 본다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml32IslandUses(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"same set", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-uses=\"ListB ListA\"></section>\n  <section data-component=\"Chart\" data-uses=\"ListA ListB\"></section>\n  <section data-component=\"Map\"></section>\n  <p>x</p>\n</main>\n"}, nil},
		{"drifted", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-uses=\"ListB ListA\"></section>\n  <section data-component=\"Chart\" data-uses=\"ListA\"></section>\n  <section data-component=\"Chart\"></section>\n</main>\n"}, []string{
			"a.html:3:28 island \"Chart\" declares data-uses \"ListA\" here but \"ListA ListB\" where it is first used",
			"a.html:4:28 island \"Chart\" declares data-uses \"\" here but \"ListA ListB\" where it is first used",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml32IslandUses(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
