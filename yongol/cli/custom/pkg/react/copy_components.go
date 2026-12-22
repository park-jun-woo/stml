//ff:func feature=react type=generator control=iteration dimension=1
//ff:what copyComponents — 계약마다 components/<name>.tsx를, 공유 모듈 components/_*.ts(x)를 src/components/에 같은 이름으로 그대로 복사한다(구현이 없는 계약은 건너뛴다)
package react

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// copyComponents copies every contract's implementation and every shared
// module as written, under the same file name. A contract without an
// implementation is skipped here; a page that uses it fails later.
func copyComponents(site *stml.Site, files map[string][]byte) error {
	var paths []string
	for _, c := range site.Components {
		if c.TSX != "" {
			paths = append(paths, c.TSX)
		}
	}
	sort.Strings(paths)
	for _, path := range append(paths, site.Shared...) {
		src, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("component file %s: %w", filepath.Base(path), err)
		}
		files["src/components/"+filepath.Base(path)] = src
	}
	return nil
}
