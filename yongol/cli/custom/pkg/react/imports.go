//ff:type feature=react type=model
//ff:what imports — 생성 TS 파일 하나의 import 목록(모듈 → 이름 → 형 전용 여부)
package react

// imports collects the named imports of one generated file: module ->
// name -> type-only.
type imports struct {
	mods map[string]map[string]bool
}
