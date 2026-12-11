//ff:type feature=stml type=model
//ff:what Capture — data-capture 짝 하나(응답 필드 → 인증 저장소)
package stml

// Capture is one "<respField> -> <sink>" pair of data-capture: on success
// the response field is stored into the sink (auth.token, auth.refresh,
// auth.pending, auth.claims.<name>).
type Capture struct {
	Field Ref
	Sink  Ref
}
