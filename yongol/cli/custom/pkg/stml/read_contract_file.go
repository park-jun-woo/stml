//ff:func feature=contract type=parser control=sequence
//ff:what readContractFile — 계약 파일 하나를 읽어 사이트에 담는다(이름이 kebab이 아니면 진단하고 뺀다)
package stml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readContractFile reads components/<name>.yaml into site.Components.
func readContractFile(site *Site, path string) []diagnostic.Diagnostic {
	name := strings.TrimSuffix(filepath.Base(path), ".yaml")
	if !kebabRe.MatchString(name) {
		return []diagnostic.Diagnostic{parseDiag(diagnostic.Pos{File: path}, CodeStructure, fmt.Sprintf("contract name %q is not kebab-case", name), "Rename the contract and its .tsx, e.g. components/post-card.yaml")}
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(path, err)}
	}
	c, diags := readContract(name, path, src)
	site.Components[name] = c
	return diags
}
