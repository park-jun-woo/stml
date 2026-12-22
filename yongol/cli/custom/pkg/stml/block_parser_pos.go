//ff:func feature=stml type=util control=sequence
//ff:what blockParser.pos — 값 안 바이트 위치를 파일 위치로
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// pos returns the file position of byte off of the value.
func (p *blockParser) pos(off int) diagnostic.Pos { return offsetPos(p.base, p.src, off) }
