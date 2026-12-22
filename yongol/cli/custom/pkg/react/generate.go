//ff:func feature=react type=generator control=iteration dimension=1
//ff:what Generate — 검사를 통과한 사이트로 Vite + React 19 + TS 프로젝트 파일들(상대 경로 → 내용)을 만든다
package react

import "errors"

// Generate turns a checked site into a Vite + React 19 + TypeScript project:
// relative path -> file content. The result depends only on the input.
func Generate(in Input) (map[string][]byte, error) {
	if in.Site == nil {
		return nil, errors.New("react: Input.Site is nil")
	}
	if in.Name == "" {
		return nil, errors.New("react: Input.Name is empty")
	}
	files := map[string][]byte{}
	if err := projectFiles(&in, files); err != nil {
		return nil, err
	}
	files["src/stml/contracts.ts"] = contractsFile(in.Site)
	if err := copyComponents(in.Site, files); err != nil {
		return nil, err
	}
	for _, l := range in.Site.Layouts {
		name := layoutComponent(l.Name)
		out, err := newView(&in, name, true, l.Root, l.Elements).file(l.Name)
		if err != nil {
			return nil, err
		}
		files["src/layouts/"+name+".tsx"] = out
	}
	for _, p := range in.Site.Pages {
		name := pageComponent(p.Name)
		out, err := newView(&in, name, false, p.Root, p.Elements).file(p.Layout)
		if err != nil {
			return nil, err
		}
		files["src/pages/"+name+".tsx"] = out
	}
	router, err := routerFile(in.Site)
	if err != nil {
		return nil, err
	}
	files["src/router.tsx"] = router
	return files, nil
}
