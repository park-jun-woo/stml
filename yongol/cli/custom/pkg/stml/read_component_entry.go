//ff:func feature=contract type=parser control=selection
//ff:what readComponentEntry — components/ 항목 하나: .yaml은 계약으로 읽고, _로 시작하는 .ts·.tsx는 공유 모듈로, 다른 .tsx는 기록하고, 나머지는 진단(STP-010)
package stml

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readComponentEntry reads one entry of components/: a .yaml contract is
// read into site, a .ts or .tsx whose name starts with _ is a shared
// module without a contract (Site.Shared), any other .tsx is recorded in
// tsx by name, anything else is not read and reported.
func readComponentEntry(site *Site, dir string, e os.DirEntry, tsx map[string]string) []diagnostic.Diagnostic {
	path := filepath.Join(dir, e.Name())
	ext := filepath.Ext(e.Name())
	switch {
	case !e.IsDir() && ext == ".yaml":
		return readContractFile(site, path)
	case !e.IsDir() && strings.HasPrefix(e.Name(), "_") && (ext == ".ts" || ext == ".tsx"):
		site.Shared = append(site.Shared, path)
		return nil
	case !e.IsDir() && ext == ".tsx":
		tsx[strings.TrimSuffix(e.Name(), ext)] = path
		return nil
	}
	return []diagnostic.Diagnostic{parseDiag(diagnostic.Pos{File: path}, CodeNotRead, "STML does not read this: components/ holds <name>.yaml contracts, <name>.tsx implementations and _<name>.ts(x) shared modules", "Move it out of components/ (contracts end in .yaml, shared modules start with _)")}
}
