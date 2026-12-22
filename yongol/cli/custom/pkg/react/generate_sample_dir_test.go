//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateSampleDir — STML_REACT_SAMPLE_DIR가 있으면 시험 사이트 생성 결과를 그 폴더에 쓴다(npm 빌드 확인용, 없으면 건너뜀)
package react

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGenerateSampleDir writes the generated sample project to
// $STML_REACT_SAMPLE_DIR so it can be built with npm by hand.
func TestGenerateSampleDir(t *testing.T) {
	dir := os.Getenv("STML_REACT_SAMPLE_DIR")
	if dir == "" {
		t.Skip("STML_REACT_SAMPLE_DIR is not set")
	}
	files, err := Generate(sampleInput(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
