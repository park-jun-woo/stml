//ff:func feature=stml type=test control=sequence
//ff:what guardErrorOff — 사슬 안 guardError의 위치, 다른 오류는 0
package stml

import (
	"errors"
	"fmt"
	"testing"
)

func TestGuardErrorOff(t *testing.T) {
	if got := guardErrorOff(fmt.Errorf("wrapped: %w", &guardError{off: 7, msg: "x"})); got != 7 {
		t.Errorf("guardError offset = %d, want 7", got)
	}
	if got := guardErrorOff(errors.New("plain")); got != 0 {
		t.Errorf("plain error offset = %d, want 0", got)
	}
}
