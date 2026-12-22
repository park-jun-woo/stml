//ff:func feature=react type=generator control=iteration dimension=1
//ff:what projectFiles — 고정 파일(package.json, index.html, vite.config.ts, tsconfig.json, main.tsx, runtime.ts, client.ts)과 openapi.yaml·style.css를 넣는다
package react

// projectFiles adds the fixed project files, openapi.yaml and style.css.
func projectFiles(in *Input, files map[string][]byte) error {
	data, err := newTemplateData(in)
	if err != nil {
		return err
	}
	fixed := [][2]string{
		{"package.json", "package.json"},
		{"index.html", "index.html"},
		{"vite.config.ts", "vite.config.ts"},
		{"tsconfig.json", "tsconfig.json"},
		{"main.tsx", "src/main.tsx"},
		{"runtime.ts", "src/stml/runtime.ts"},
		{"client.ts", "src/api/client.ts"},
	}
	for _, f := range fixed {
		out, err := renderTemplate(f[0], data)
		if err != nil {
			return err
		}
		files[f[1]] = out
	}
	files["openapi.yaml"] = in.OpenAPI
	if in.Style != nil {
		files["src/style.css"] = in.Style
	}
	return nil
}
