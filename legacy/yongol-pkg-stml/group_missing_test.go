//ff:func feature=stml type=test control=iteration dimension=1
//ff:what groupMissing — 동적 그룹에 빠진 어휘를 고정 순서(fetch, each, link, label-field)로
package stml

import (
	"slices"
	"testing"
)

func TestGroupMissing(t *testing.T) {
	r := &Ref{Name: "x"}
	rows := []struct {
		g    SitemapGroup
		want []string
	}{
		{SitemapGroup{}, []string{"data-fetch", "data-each", "data-link", "data-label-field"}},
		{SitemapGroup{Fetch: r, Link: r}, []string{"data-each", "data-label-field"}},
		{SitemapGroup{Fetch: r, Each: r, Link: r, LabelField: r}, nil},
	}
	for _, row := range rows {
		if got := groupMissing(&row.g); !slices.Equal(got, row.want) {
			t.Errorf("groupMissing(%+v) = %v, want %v", row.g, got, row.want)
		}
	}
}
