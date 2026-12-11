//ff:func feature=stml type=rule control=sequence
//ff:what unreadKeyAt — 응답 키 하나를 읽는 곳이 없는지
package stml

import "fmt"

// unreadKeyAt reports a response key with no reader.
func unreadKeyAt(s *scope, k *keyInfo) []finding {
	if !k.response() || len(k.Readers) > 0 {
		return nil
	}
	return []finding{{k.Writers[0].Ref.Pos, fmt.Sprintf("ctx[%q] is written but nothing in this file reads it", k.Name), "Pass it to a component with data-in, or drop the data-out entry"}}
}
