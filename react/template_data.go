//ff:type feature=react type=model
//ff:what templateData — 고정 파일 틀에 넣는 값(패키지 이름, 문서 제목, index.html head, style.css 여부, 인증 설정, 공개 op 목록, package.json 의존성)
package react

// templateData is what the fixed templates read.
type templateData struct {
	Name            string       // npm package name
	Title           string       // <title> and og:title: Head.Title, else Name
	Head            Head         // the rest of index.html <head>
	Style           bool         // src/style.css is emitted
	Store           string       // localStorage | memory
	AccessKey       string       // storage key of the access token
	RefreshKey      string       // storage key of the refresh token
	TokenField      string       // Auth.TokenField
	RefreshField    string       // Auth.RefreshField
	RefreshCall     string       // TS object {method, path} of Auth.RefreshOp, or null
	RoleField       string       // Auth.RoleField
	PublicOps       []string     // "METHOD /path" of every public op, sorted
	Dependencies    []dependency // package.json dependencies: fixed + Input.Packages, name order
	DevDependencies []dependency // package.json devDependencies, name order
}
