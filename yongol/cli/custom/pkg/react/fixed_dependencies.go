//ff:func feature=react type=util control=selection
//ff:what fixedDependencies — 생성 앱이 늘 쓰는 dependencies·devDependencies(style.css가 있으면 Tailwind 둘을 더한다)
package react

// fixedDependencies are the dependencies and devDependencies every
// generated app has; with a style.css the Tailwind pair joins devDependencies.
func fixedDependencies(style bool) (deps, dev map[string]string) {
	deps = map[string]string{
		"@tanstack/react-query": "^5.108.7",
		"openapi-fetch":         "^0.17.0",
		"react":                 "^19.3.1",
		"react-dom":             "^19.3.1",
		"react-router":          "^7.18.7",
	}
	dev = map[string]string{
		"@types/react":         "^19.3.3",
		"@types/react-dom":     "^19.3.0",
		"@vitejs/plugin-react": "^6.3.1",
		"openapi-typescript":   "^7.13.0",
		"typescript":           "~5.9.3",
		"vite":                 "^8.4.1",
	}
	if style {
		dev["@tailwindcss/vite"] = "^4.3.5"
		dev["tailwindcss"] = "^4.3.5"
	}
	return deps, dev
}
