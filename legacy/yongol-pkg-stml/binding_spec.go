//ff:type feature=stml type=model
//ff:what bindingSpec — 짝 속성 하나의 문법(화살표 방향, 허용 원천, 대상 꼴, 대상 생략 가능 여부)
package stml

// bindingSpec is the grammar of one mapping attribute. With arrow "->" an
// item reads "<from> -> <to>"; with "<-" it reads "<to> <- <from>".
type bindingSpec struct {
	arrow      string
	kinds      []SourceKind      // allowed kinds of from (SourceEvent: a bare event name)
	to         func(string) bool // shape of to
	toWhat     string
	optionalTo bool // "<from>" alone is allowed (single required segment)
}
