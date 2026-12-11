//ff:func feature=react type=test control=sequence
//ff:what TestGeneratePackages — Packages가 없으면 package.json이 고정 틀 그대로, 있으면 dependencies에 이름순으로 합치고, 고정 의존성과 같은 이름·빈 이름은 오류
package react

import (
	"strings"
	"testing"
)

func TestGeneratePackages(t *testing.T) {
	in := sampleInput(t)
	files, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "name": "sample-app",
  "private": true,
  "version": "0.0.0",
  "type": "module",
  "scripts": {
    "gen:api": "openapi-typescript openapi.yaml -o src/api/schema.d.ts",
    "dev": "vite",
    "build": "npm run gen:api && tsc -b && vite build"
  },
  "dependencies": {
    "@tanstack/react-query": "^5.108.7",
    "openapi-fetch": "^0.17.0",
    "react": "^19.3.1",
    "react-dom": "^19.3.1",
    "react-router": "^7.18.7"
  },
  "devDependencies": {
    "@tailwindcss/vite": "^4.3.5",
    "@types/react": "^19.3.3",
    "@types/react-dom": "^19.3.0",
    "@vitejs/plugin-react": "^6.3.1",
    "openapi-typescript": "^7.13.0",
    "tailwindcss": "^4.3.5",
    "typescript": "~5.9.3",
    "vite": "^8.4.1"
  }
}
`
	if got := string(files["package.json"]); got != want {
		t.Errorf("package.json without packages:\n%s", got)
	}

	in.Packages = map[string]string{"zod": "^4.1.0", "uqr": "^0.1.2", "@scope/x": "~1.0.0"}
	files, err = Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	deps := `  "dependencies": {
    "@scope/x": "~1.0.0",
    "@tanstack/react-query": "^5.108.7",
    "openapi-fetch": "^0.17.0",
    "react": "^19.3.1",
    "react-dom": "^19.3.1",
    "react-router": "^7.18.7",
    "uqr": "^0.1.2",
    "zod": "^4.1.0"
  },
`
	if got := string(files["package.json"]); !strings.Contains(got, deps) {
		t.Errorf("package.json with packages:\n%s", got)
	}

	for _, name := range []string{"react", "typescript", "tailwindcss", ""} {
		in.Packages = map[string]string{"uqr": "^0.1.2", name: "^1.0.0"}
		if _, err := Generate(in); err == nil || !strings.Contains(err.Error(), `package "`+name+`" in Packages`) {
			t.Errorf("package %q: error %v", name, err)
		}
	}
	in.Style = nil
	in.Packages = map[string]string{"tailwindcss": "^4.3.5"}
	if _, err := Generate(in); err != nil {
		t.Errorf("tailwindcss without a style is not fixed: %v", err)
	}
}
