//ff:type feature=react type=model
//ff:what Auth — 생성 앱의 인증 설정(토큰 필드, refresh 필드·op, 저장 방식, 역할 클레임)
package react

// Auth is manifest.yaml frontend.auth as the generated app uses it.
type Auth struct {
	TokenField   string // response/session field holding the access token
	RefreshField string // field holding the refresh token (also the refresh op's body field)
	RefreshOp    string // operationId that trades a refresh token for a new pair; "" = no refresh
	Store        string // localStorage | memory
	RoleField    string // claim the data-roles guard reads; "" = role guards off
}
