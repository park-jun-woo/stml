//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateNoStyle — style.css가 없으면 src/style.css도, Tailwind 의존성·Vite 플러그인도 넣지 않는다
package react

import (
	"strings"
	"testing"
)

func TestGenerateNoStyle(t *testing.T) {
	in := sampleInput(t)
	in.Style = nil
	files, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["src/style.css"]; ok {
		t.Error("src/style.css emitted without a style")
	}
	for _, name := range []string{"package.json", "vite.config.ts", "src/main.tsx"} {
		got := string(files[name])
		if strings.Contains(got, "tailwind") || strings.Contains(got, "style.css") {
			t.Errorf("%s without a style:\n%s", name, got)
		}
	}
	if !strings.Contains(string(files["vite.config.ts"]), "plugins: [react()],") {
		t.Errorf("vite.config.ts:\n%s", files["vite.config.ts"])
	}
}
