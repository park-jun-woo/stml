//ff:func feature=stml type=test control=iteration dimension=1
//ff:what nameDiag — 이름 꼴 파일은 진단 없음, "-detail"·대문자·한글은 1:1 STP-009
package stml

import "testing"

func TestNameDiag(t *testing.T) {
	rows := []struct {
		name string
		want int
	}{{"post-detail", 0}, {"home_2", 0}, {"-detail", 1}, {"Home", 1}, {"한글", 1}}
	for _, r := range rows {
		got := nameDiag("f/"+r.name+".html", r.name)
		if len(got) != r.want {
			t.Fatalf("nameDiag(%q) = %v, want %d", r.name, got, r.want)
		}
		if r.want == 1 && (got[0].Code != CodeStructure || got[0].Line != 1 || got[0].Col != 1 || got[0].File != "f/"+r.name+".html") {
			t.Errorf("nameDiag(%q) = %v", r.name, got[0])
		}
	}
}
