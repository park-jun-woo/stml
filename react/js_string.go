//ff:func feature=react type=util control=sequence
//ff:what jsString — 글자를 JS/JSON 글자 리터럴로(큰따옴표, HTML 이스케이프 없음)
package react

import (
	"bytes"
	"encoding/json"
)

// jsString quotes s as a JSON string, which is also a JS string literal.
func jsString(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes
	return string(bytes.TrimRight(b.Bytes(), "\n"))
}
