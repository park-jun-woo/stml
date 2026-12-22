//ff:type feature=react type=model
//ff:what namer — 생성 파일 하나 안에서 겹치지 않는 TS 이름을 나눠 준다
package react

// namer hands out identifiers that are unique within one generated file.
type namer struct {
	taken map[string]bool
}
