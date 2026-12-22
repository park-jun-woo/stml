//ff:func feature=react type=generator control=sequence
//ff:what newTemplateData — 입력에서 고정 파일 틀 값을 만든다(제목 기본값, 저장 방식 기본값, refresh op 호출, 공개 op 목록, 고정 의존성 + Packages)
package react

import "fmt"

// newTemplateData fills the template values from the input.
func newTemplateData(in *Input) (templateData, error) {
	data := templateData{
		Name:         in.Name,
		Title:        in.Name,
		Head:         in.Head,
		Style:        in.Style != nil,
		Store:        in.Auth.Store,
		AccessKey:    in.Name + ".access_token",
		RefreshKey:   in.Name + ".refresh_token",
		TokenField:   in.Auth.TokenField,
		RefreshField: in.Auth.RefreshField,
		RefreshCall:  "null",
		RoleField:    in.Auth.RoleField,
		PublicOps:    publicOps(in.Ops),
	}
	deps, dev, err := packageDependencies(in)
	if err != nil {
		return data, err
	}
	data.Dependencies, data.DevDependencies = deps, dev
	if in.Head.Title != "" {
		data.Title = in.Head.Title
	}
	if data.Store == "" {
		data.Store = "memory"
	}
	if in.Auth.RefreshOp == "" {
		return data, nil
	}
	op, ok := in.Ops[in.Auth.RefreshOp]
	if !ok {
		return data, fmt.Errorf("auth refresh op %q is not in Ops", in.Auth.RefreshOp)
	}
	data.RefreshCall = "{ method: " + jsString(op.Method) + ", path: " + jsString(op.Path) + " }"
	return data, nil
}
