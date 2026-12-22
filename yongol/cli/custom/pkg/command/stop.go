//ff:func feature=stml type=command control=sequence
//ff:what 오류 종료
package command

import (
	"errors"
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func Stop(tm.Context, tm.Backing) error {
	return errors.New("STML 오류를 수정한 뒤 다시 실행하세요")
}
