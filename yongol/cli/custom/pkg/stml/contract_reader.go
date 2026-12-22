//ff:type feature=contract type=model
//ff:what contractReader — 계약 YAML 하나를 읽는 상태(파일, 원문, 진단)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// contractReader reads one contract from its YAML node tree.
type contractReader struct {
	file  string
	src   []byte
	diags []diagnostic.Diagnostic
}
