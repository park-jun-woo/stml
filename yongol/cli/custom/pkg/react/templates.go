//ff:type feature=react type=model
//ff:what templateFS — 생성 프로젝트의 고정 파일 틀(templates/*.tmpl: package.json, index.html, vite.config.ts, tsconfig.json, main.tsx, runtime.ts, client.ts)
package react

import "embed"

// templateFS holds the fixed files of the generated project (text/template).
//
//go:embed templates/*.tmpl
var templateFS embed.FS
