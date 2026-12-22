//ff:func feature=stml type=command control=sequence
//ff:what 경로 인자가 없으면 기본 경로 반환
package command

import (
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func directory(c tm.Context, b tm.Backing, key string) (string, error) {
	dir, err := tm.OptArg[string](c, b, key)
	if err != nil || dir != "" {
		return dir, err
	}
	return tm.Arg[string](c, b, "base")
}
