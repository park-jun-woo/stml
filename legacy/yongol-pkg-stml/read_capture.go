//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what readCapture — data-capture "응답필드 -> 저장소" 목록을 읽는다
package stml

// captureSpec is the grammar of data-capture.
var captureSpec = bindingSpec{arrow: "->", kinds: []SourceKind{SourceField}, to: isSink, toWhat: "a sink (auth.token, auth.refresh, auth.pending, auth.claims.<name>)"}

// readCapture reads data-capture.
func readCapture(d *decorator, el *Element, a Attr) {
	for _, b := range d.bindings(a, captureSpec) {
		el.Captures = append(el.Captures, Capture{Field: Ref{Name: b.From.Name, Pos: b.From.Pos}, Sink: b.To})
	}
}
