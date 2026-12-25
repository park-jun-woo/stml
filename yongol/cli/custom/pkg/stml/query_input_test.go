//ff:func feature=stml type=test control=sequence
//ff:what URL 쿼리 읽기는 이름을 그대로 보존하며 출력·리터럴과 구별한다
package stml

import (
	"slices"
	"strings"
	"testing"
)

func TestQueryInput(t *testing.T) {
	const page = `<main data-route="/confirm">
  <form data-component="confirm" data-in='{code: ctx["query"]["user_code"], hint: "state"}' data-out='{change: ctx["query"]["changed"]}'></form>
</main>`
	files := map[string]string{
		"confirm.html":            page,
		"components/confirm.yaml": "props:\n  code: {type: string}\n  hint: {type: string}\nevents:\n  change: {type: string}\n",
		"components/confirm.tsx":  `import type { ConfirmProps } from "../stml/contracts"; export function Confirm({code, hint, onChange}: ConfirmProps) { return <input aria-label={hint?.data} value={code?.data ?? ""} onChange={e => onChange(e.target.value)} /> }`,
	}
	site, ds := ParseDir(writeSite(t, files))
	if len(ds) != 0 || len(site.Pages) != 1 || site.Pages[0].Route != "/confirm" {
		t.Fatalf("parse: %v", ds)
	}
	if ds := Check(site); len(ds) != 0 {
		t.Fatalf("check: %v", ds)
	}
	el := site.Pages[0].Elements[1]
	read := el.In.Entries[0]
	if read.Name != "code" || !slices.Equal(read.Value.Ref.Path, []string{KeyQuery, "user_code"}) ||
		el.In.Entries[1].Value.Kind != ValueLiteral || !slices.Equal(el.Out.Entries[0].Value.Ref.Path, []string{KeyQuery, "changed"}) {
		t.Fatalf("in=%+v out=%+v", el.In, el.Out)
	}
	files["confirm.html"] = strings.Replace(page, `ctx["query"]["user_code"]`, `ctx["query"]`, 1)
	if got := siteCodes(writeSite(t, files)); !slices.Contains(got, CodeReservedRead) {
		t.Fatalf("whole query: %v", got)
	}
}
