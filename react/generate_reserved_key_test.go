//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateReservedKey — 예약어 ctx 키(export)는 번호 붙은 지역 이름으로(문법은 그대로)
package react

import (
	"strings"
	"testing"
)

func TestGenerateReservedKey(t *testing.T) {
	in := sampleInput(t)
	p := pageByName(in.Site, "post-list")
	elementNamed(p.Elements, "ListPosts").Out = obj(ent("items", ref("export")))
	elementNamed(p.Elements, "post-list").In = obj(ent("posts", ref("export")))
	files, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["src/pages/PostListPage.tsx"])
	for _, want := range []string{
		`const export2 = slotOf(listPostsQuery, (d) => d["items"], `,
		`<PostList posts={export2} `,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %s\n%s", want, src)
		}
	}
}
