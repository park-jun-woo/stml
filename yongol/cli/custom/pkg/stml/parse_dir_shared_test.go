//ff:func feature=contract type=test control=iteration dimension=1
//ff:what ParseDir 공유 모듈 — components/_*.ts·_*.tsx는 계약 없이 Site.Shared에 경로 순으로 담기고, _ 없는 .ts는 STP-010, _ 이름 계약은 STP-009, _ 이름 data-component는 STP-007
package stml

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestParseDirShared(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"home.html":                 `<main><section data-component="post-card"></section></main>`,
		"components/post-card.yaml": "props: {}\n",
		"components/post-card.tsx":  "import { money } from './_format';\nexport function PostCard() { return null }\n",
		"components/_format.ts":     "export function money() { return '' }\n",
		"components/_ui-kit.tsx":    "export function Pill() { return null }\n",
	})
	site, diags := ParseDir(dir)
	if len(diags) != 0 {
		t.Fatalf("diags: %v", diags)
	}
	want := []string{filepath.Join(dir, "components", "_format.ts"), filepath.Join(dir, "components", "_ui-kit.tsx")}
	if !slices.Equal(site.Shared, want) || len(site.Components) != 1 {
		t.Errorf("shared %v, components %v", site.Shared, site.Components)
	}
	if got := siteCodes(dir); len(got) != 0 {
		t.Errorf("check: %v", got)
	}
	bad := map[string][]string{
		"components/format.ts":    {CodeNotRead},
		"components/_ui-kit.yaml": {CodeStructure},
	}
	for name, codes := range bad {
		d := writeSite(t, map[string]string{"home.html": `<main></main>`, name: "props: {}\n"})
		if got := siteCodes(d); !slices.Equal(got, codes) {
			t.Errorf("%s: %v, want %v", name, got, codes)
		}
	}
	use := writeSite(t, map[string]string{"home.html": `<main><section data-component="_ui-kit"></section></main>`, "components/_ui-kit.tsx": "export {}\n"})
	if got := siteCodes(use); !slices.Equal(got, []string{CodeValue}) {
		t.Errorf("data-component=\"_ui-kit\": %v", got)
	}
}
