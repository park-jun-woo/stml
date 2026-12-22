//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what sampleContracts — 시험 사이트 계약들(구현 .tsx를 dir에 써 둔다)
package react

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// sampleContracts writes the sample component files into dir and returns
// their contracts.
func sampleContracts(t *testing.T, dir string) map[string]*stml.Contract {
	t.Helper()
	tsx := map[string]string{}
	for name, src := range sampleTSXFiles {
		path := filepath.Join(dir, name+".tsx")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		tsx[name] = path
	}
	return map[string]*stml.Contract{
		"app-nav":       contract("app-nav", tsx["app-nav"], nil),
		"login-form":    withEvent(contract("login-form", tsx["login-form"], nil), "submit", schemaObj([]string{"email", "password"}, "email", "string", "password", "string")),
		"post-list":     withEvent(contract("post-list", tsx["post-list"], []string{"posts"}, "posts", "[]#Post"), "search", schemaOf("string")),
		"post-form":     withEvent(contract("post-form", tsx["post-form"], nil), "submit", schemaObj([]string{"title", "body"}, "title", "string", "body", "string")),
		"post-view":     withEvent(contract("post-view", tsx["post-view"], []string{"post"}, "post", "#Post"), "delete", schemaObj(nil, "reason", "string")),
		"profile-card":  contract("profile-card", tsx["profile-card"], []string{"me"}, "me", "#User", "greeting", "string", "user-id", "string", "title", "string"),
		"notice":        contract("notice", tsx["notice"], nil, "message", "string"),
		"revoke-button": withEvent(contract("revoke-button", tsx["revoke-button"], nil), "revoke", schemaOf("boolean")),
	}
}
