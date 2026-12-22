//ff:func feature=stml type=command control=sequence
//ff:what OpenCLI 동작 함수 등록
package command

import (
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

var Funcs = tm.Registry{
	"Read":    {Fn: Read, Usage: "in: {dir: string, base: string, sub: string}\nout: {site: any, diagnostics: any}"},
	"Inspect": {Fn: Inspect, Usage: "in: {site: any}\nout: {diagnostics: any}"},
	"Report":  {Fn: Report, Usage: "in: {diagnostics: any}\nout: {errors: int}"},
	"Stop":    {Fn: Stop, Usage: "in: {}"},
	"Summary": {Fn: Summary, Usage: "in: {site: any}"},
	"JSON":    {Fn: JSON, Usage: "in: {site: any}"},
	"Render":  {Fn: Render, Usage: "in: {site: any}\nout: {files: any}"},
	"Save":    {Fn: Save, Usage: "in: {files: any, out: string, base: string}"},
}
