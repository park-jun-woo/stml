//ff:func feature=stml type=test control=sequence
//ff:what guardError.Error — 문구만 돌려준다(위치는 붙이지 않음)
package stml

import "testing"

func TestGuardErrorError(t *testing.T) {
	if got := (&guardError{off: 7, msg: `missing ")"`}).Error(); got != `missing ")"` {
		t.Errorf("Error() = %q", got)
	}
}
