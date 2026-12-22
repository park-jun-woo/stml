//ff:func feature=react type=generator control=iteration dimension=1
//ff:what packageDependencies — 고정 의존성에 Input.Packages를 합친 dependencies·devDependencies(이름순). 고정 의존성과 같은 이름이면 오류
package react

import (
	"fmt"
	"sort"
)

// packageDependencies merges in.Packages into the fixed dependencies and
// lists both package.json maps in name order. A package the generated app
// already depends on (dependencies or devDependencies) is an error: its
// version is stml's, not the project's.
func packageDependencies(in *Input) (deps, dev []dependency, err error) {
	fixed, fixedDev := fixedDependencies(in.Style != nil)
	names := make([]string, 0, len(in.Packages))
	for name := range in.Packages {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		_, inDeps := fixed[name]
		_, inDev := fixedDev[name]
		if name == "" || inDeps || inDev {
			return nil, nil, fmt.Errorf("package %q in Packages: empty or already a fixed dependency of the generated app", name)
		}
		fixed[name] = in.Packages[name]
	}
	return sortedDependencies(fixed), sortedDependencies(fixedDev), nil
}
