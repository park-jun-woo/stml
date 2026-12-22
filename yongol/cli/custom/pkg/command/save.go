//ff:func feature=stml type=command control=sequence
//ff:what 생성 파일을 출력 폴더 아래에 기록
package command

import (
	"fmt"
	tm "github.com/tangine/tangine/go/pkg/tangine"
	"os"
	"path/filepath"
)

func Save(c tm.Context, b tm.Backing) error {
	files, e := tm.Arg[map[string][]byte](c, b, "files")
	if e != nil {
		return e
	}
	dir, e := directory(c, b, "out")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer root.Close()
	for name, data := range files {
		if e = root.MkdirAll(filepath.Dir(name), 0755); e != nil {
			return e
		}
		if e = root.WriteFile(name, data, 0644); e != nil {
			return e
		}
	}
	_, e = fmt.Printf("generated %d files in %s\n", len(files), dir)
	return e
}
