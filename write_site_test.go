//ff:func feature=stml type=test-helper control=iteration dimension=1
//ff:what writeSite — 시험용 프런트 디렉터리를 임시 폴더에 쓴다(경로 → 내용, 하위 폴더 자동 생성)
package stml

import (
	"os"
	"path/filepath"
	"testing"
)

// writeSite writes files (relative path → content) under a fresh temporary
// directory and returns it.
func writeSite(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
