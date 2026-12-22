//ff:func feature=react type=test control=iteration dimension=2
//ff:what TestGenerateKeyLines — 시험 사이트 생성 결과의 파일 구성과 요점 줄(fetch, action, 이벤트 콜백, query 쓰기, 세션, carry, 레이아웃, 메뉴, 가드, 공유 모듈, Tailwind)
package react

import (
	"sort"
	"strings"
	"testing"
)

func TestGenerateKeyLines(t *testing.T) {
	files, err := Generate(sampleInput(t))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	wantFiles := []string{
		"index.html", "openapi.yaml", "package.json",
		"src/api/client.ts", "src/components/_format.ts",
		"src/components/app-nav.tsx", "src/components/login-form.tsx", "src/components/notice.tsx",
		"src/components/post-form.tsx", "src/components/post-list.tsx", "src/components/post-view.tsx",
		"src/components/profile-card.tsx",
		"src/components/revoke-button.tsx",
		"src/layouts/MainLayout.tsx", "src/main.tsx",
		"src/pages/LoginPage.tsx", "src/pages/PostCreatedPage.tsx", "src/pages/PostDetailPage.tsx",
		"src/pages/PostListPage.tsx", "src/pages/ProfilePage.tsx",
		"src/router.tsx", "src/stml/contracts.ts", "src/stml/runtime.ts", "src/style.css",
		"tsconfig.json", "vite.config.ts",
	}
	if strings.Join(names, "\n") != strings.Join(wantFiles, "\n") {
		t.Fatalf("files:\n%s\nwant:\n%s", strings.Join(names, "\n"), strings.Join(wantFiles, "\n"))
	}
	want := map[string][]string{
		"src/pages/PostListPage.tsx": {
			`const [searchParams, setSearchParams] = useSearchParams();`,
			`const queryQ = literal(searchParams.get("q") ?? undefined);`,
			`queryKey: ["ListPosts", { q: queryQ.data, limit: 20, page: queryPage.data, draft: queryDraft.data }],`,
			`queryFn: () => call(() => api.GET("/api/posts", { params: { query: { q: queryQ.data, limit: 20, page: (queryPage.data === undefined ? undefined : Number(queryPage.data)), draft: (queryDraft.data === undefined ? undefined : queryDraft.data === "true") } } })),`,
			`const posts = slotOf(listPostsQuery, (d) => d["items"], queryQ.pending || queryPage.pending || queryDraft.pending);`,
			`mutationFn: (e: EventValue<PostFormProps, "onSubmit">) => call(() => api.POST("/api/posts", { body: { title: need(e["title"]), body: need(e["body"]) } })),`,
			`void queryClient.invalidateQueries({ queryKey: ["ListPosts"] });`,
			`void navigate("/posts/created", { state: { "created-id": d["id"] } });`,
			`<PostList posts={posts} onSearch={(v) => setSearchParams((prev) => withQuery(prev, "q", String(v)))} links={{ "post-detail": "/posts/:PostID" }} />`,
			`<PostForm onSubmit={(v) => createPostMutation.mutate(v)} />`,
			`<section className="page posts">`,
		},
		"src/pages/PostDetailPage.tsx": {
			`const routePostID = literal(params["PostID"]);`,
			`enabled: routePostID.data !== undefined,`,
			`const post = slotOf(getPostQuery, (d) => d, routePostID.pending);`,
			`api.DELETE("/api/posts/{id}", { params: { path: { id: Number(need(routePostID.data)) }, query: { reason: e["reason"] } } })`,
		},
		"src/pages/LoginPage.tsx": {
			`call(() => api.POST("/api/login", { body: need(e) }), true)`,
			`saveSession({ access: d["access_token"], refresh: d["refresh_token"] });`,
			`void navigate("/posts");`,
		},
		"src/pages/PostCreatedPage.tsx": {
			`const carryCreatedId = opaque(carryOf(location.state, "created-id"));`,
		},
		"src/pages/ProfilePage.tsx": {
			`const claimSub = opaque(claims["sub"]);`,
			`const envAPPTITLE = literal(import.meta.env.VITE_APP_TITLE as string | undefined);`,
			`enabled: sub(me, "id").data !== undefined,`,
			`<ProfileCard me={me} greeting={literal("hello")} userId={claimSub} title={envAPPTITLE} />`,
			`mutationFn: (_e: EventValue<RevokeButtonProps, "onRevoke">) => call(() => api.POST("/api/sessions/revoke")),`,
			`<RevokeButton onRevoke={(v) => revokeSessionsMutation.mutate(v)} />`,
		},
		"src/layouts/MainLayout.tsx": {
			`const menu = useMenu(MENU);`,
			`{ label: "Profile", href: "/profile", access: "auth", roles: ["admin", "member"], children: [] },`,
			`void call(() => api.POST("/api/logout", { body: { refresh_token: refreshToken() ?? "" } }))`,
			`void navigate("/login", { replace: true });`,
			`<AppNav menu={menu} onLogout={logoutHandler} />`,
			`<Outlet />`,
		},
		"src/router.tsx": {
			`const ENTRY = "/login" as string | null;`,
			`const HOME = "/posts" as string | null;`,
			`{ path: "/", element: <RootRedirect /> },`,
			`element: <Guard access="auth" roles={["admin", "member"]} />,`,
			`{ path: "/posts/:PostID", element: <PostDetailPage /> },`,
		},
		"src/stml/contracts.ts": {
			`posts: Slot<(components["schemas"]["Post"])[]>;`,
			`onDelete?: (value: { reason?: string }) => void;`,
		},
		"src/stml/runtime.ts": {
			`const REFRESH_CALL = { method: "POST", path: "/api/refresh" } as RefreshCall | null;`,
			`const STORE = "localStorage" as string;`,
			`export function slotOf<D, T>(source: Source<D>, pick: (data: D) => T | undefined, waiting = false): Slot<T> {`,
		},
		"src/api/client.ts": {
			`"POST /api/login",`,
			`"POST /api/refresh",`,
		},
		"src/main.tsx": {
			`import './style.css';`,
		},
		"src/components/_format.ts": {
			`export function shortTitle(`,
		},
		"package.json": {
			`"@tailwindcss/vite": "^4.3.5",`,
			`"tailwindcss": "^4.3.5",`,
		},
		"vite.config.ts": {
			`import tailwindcss from '@tailwindcss/vite';`,
			`plugins: [react(), tailwindcss()],`,
		},
	}
	for name, lines := range want {
		got := string(files[name])
		for _, line := range lines {
			if !strings.Contains(got, line) {
				t.Errorf("%s: missing %s\n--- got ---\n%s", name, line, got)
			}
		}
	}
	for name, content := range files {
		if strings.Contains(string(content), "useEffect") {
			t.Errorf("%s uses useEffect", name)
		}
	}
}
