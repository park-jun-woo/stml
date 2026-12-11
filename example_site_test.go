//ff:func feature=stml type=test-helper control=iteration dimension=1
//ff:what exampleSite — codes.yaml 예시(파일마다 "<!-- path -->" 줄, 없으면 페이지 하나)를 임시 프런트 폴더에 쓴다(.html·.yaml·.tsx)
package stml

import (
	"regexp"
	"strings"
	"testing"
)

// exampleFileRe is the line that starts a file in a multi-file example.
var exampleFileRe = regexp.MustCompile(`^<!-- ([a-z][\w./-]*\.(?:html|yaml|tsx)) -->$`)

// exampleSite writes an example of codes.yaml as a frontend directory and
// returns it. Lines up to the first "<!-- path -->" line belong to page.html.
func exampleSite(t *testing.T, example string) string {
	t.Helper()
	files := map[string]string{}
	cur := "page.html"
	for _, line := range strings.Split(strings.TrimRight(example, "\n"), "\n") {
		if m := exampleFileRe.FindStringSubmatch(line); m != nil {
			cur = m[1]
			continue
		}
		files[cur] += line + "\n"
	}
	return writeSite(t, files)
}
