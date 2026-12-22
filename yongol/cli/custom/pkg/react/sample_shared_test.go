//ff:func feature=react type=test-helper control=sequence
//ff:what sampleShared — 시험 사이트 공유 모듈(components/_format.ts)을 dir에 써 두고 경로를 돌려준다
package react

import (
	"os"
	"path/filepath"
	"testing"
)

// sampleShared writes the sample shared module into dir and returns its
// path; post-view imports it.
func sampleShared(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "_format.ts")
	src := "export function shortTitle(title: string | undefined): string {\n  return (title ?? '').slice(0, 40);\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
