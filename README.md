# STML

![버전](https://img.shields.io/badge/version-v1.0.3-blue) ![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8) [![MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

**STML은 HTML에 화면의 데이터 흐름을 선언하고 검증하는 Go 라이브러리와 CLI다.** 어떤 API에서 데이터를 읽고, 어느 컴포넌트에 전달하고, 사용자가 제출하면 무엇을 다시 조회할지 한 문서에 적는다.

STML(SSOT Template Markup Language)은 화면 명세를 읽어 검사하고 React 프로젝트를 메모리에 생성한다. [용골](https://github.com/park-jun-woo/yongol)은 이 결과를 OpenAPI, 스타일, 기능 명세와 교차 검증하고 파일로 저장한다.

## 시작하기

소스를 확인하려면 Go 1.27.5 이상에서 다음 명령을 실행한다.

```sh
git clone https://github.com/park-jun-woo/stml.git
cd stml
GOWORK=off go test ./...
```

아래 예시에서 게시글 조회 결과는 `ctx["post"]`를 거쳐 화면에 표시된다. 댓글 폼이 제출되면 `CreateComment`가 실행되고 `GetPost`를 다시 조회한다.

```html
<main data-route="/posts/:PostID">
  <article data-fetch="GetPost" data-in='{PostID: ctx["route"]["PostID"]}' data-out='ctx["post"]'></article>
  <article data-component="post-view" data-in='{post: ctx["post"]}'></article>
  <form data-component="comment-form" data-out='{submit: ctx["comment"]}'></form>
  <section data-action="CreateComment" data-in='{PostID: ctx["route"]["PostID"], body: ctx["comment"]}' data-invalidates="GetPost"></section>
</main>
```

## 설계

- **그리지 않는다.** 페이지·레이아웃에는 뼈대 요소(`main section article aside header footer nav form div search dialog ul li`, 레이아웃의 `<slot data-outlet>`)와 컴포넌트 자리만 둔다. 글자·입력·목록·조건 표시는 사용자가 쓰는 React 컴포넌트(`components/<name>.tsx`)가 한다.
- **요소는 셋이다.** `data-fetch="Op"`(GET 호출), `data-action="Op"`(비-GET 호출), `data-component="name"`(컴포넌트). 셋 다 `data-in`으로 받고 `data-out`으로 내보낸다.
- **값은 `ctx`로만 흐른다.** `data-in='{id: ctx["route"]["PostID"]}'`, `data-out='ctx["post"]'`. 블록 문법은 TANGDOWN 입력·출력 블록과 같다. 예약 키는 `route`, `query`, `current-claim`, `carry`, `env`, `session`이다.
- **컴포넌트는 계약을 갖는다.** `components/<name>.yaml`에 props·required·events를 JSON Schema 부분집합(OpenAPI `$ref` 포함)으로 적는다. 생성기가 이것으로 TypeScript 형을 만든다.
- **action은 이벤트로 실행된다.** action은 컴포넌트가 쓴 이벤트 키를 정확히 하나 읽고, 그 이벤트가 action을 실행한다.

문법 전체는 [GRAMMAR.md](yongol/cli/custom/pkg/stml/GRAMMAR.md)(한국어)에, 진단 코드는 [codes.yaml](yongol/cli/custom/pkg/stml/codes.yaml)에 있다.

### URL 쿼리를 화면에 전달하기

`GET /confirm?user_code=ABC` 화면에서 확인 코드가 필요하면 컴포넌트에 `data-in='{code: ctx["query"]["user_code"]}'`를 적는다. React의 `useSearchParams`로 읽은 값은 `code` 속성으로 전달된다. 생략한 값은 `undefined`, 명시한 빈 값은 빈 문자열이다.

용골 v1.2.1의 전체 검사에서는 같은 앱의 GET 경로와 일치하는 페이지의 실제 읽기를 `OATGL-001`에 반영한다. 허용 쿼리의 이름·형식은 OpenAPI에서 관리한다. [STML 문법서](yongol/cli/custom/pkg/stml/GRAMMAR.md)에서 입력과 출력 바인딩을 확인할 수 있다.

## 프런트 폴더

| 경로 | 내용 |
|---|---|
| `*.html` | 페이지. 파일 이름 = 페이지 이름 |
| `layouts/*.html` | 레이아웃 |
| `sitemap.html` | 사이트맵(메뉴, 접근·레이아웃 상속, 첫 화면). 없어도 된다 |
| `components/<name>.yaml` | 컴포넌트 계약 |
| `components/<name>.tsx` | 컴포넌트 구현(사람이 쓴다, 생성 프로젝트로 그대로 복사) |

## 패키지

모듈 `github.com/park-jun-woo/stml`.

| 패키지 | 내용 |
|---|---|
| `stml`(뿌리) | 모델(`Site`, `Page`, `Layout`, `Element`, `Block`, `Contract`, `Schema`, `Sitemap` …), 파서, 컴포넌트 계약, 단독 검사, 진단 코드(`codes.yaml`, `codes_gen.go`), `GRAMMAR.md` |
| `react` | React 생성기. Vite + React 19 + TypeScript 프로젝트(react-router, TanStack Query, openapi-fetch) |

## 공개 API

```go
// stml
func ParseDir(dir string) (*Site, []diagnostic.Diagnostic) // 프런트 폴더 하나를 읽는다(STP-* 진단)
func Check(site *Site) []diagnostic.Diagnostic             // 단독 검사(STV-* check, STL-* lint)
var Grammar string                                         // GRAMMAR.md
var CodeInfos []diagnostic.CodeInfo                        // codes.yaml(은퇴 코드 포함)
const CodeRead, CodeSyntax, …                              // 진단 코드 상수(codes_gen.go)

// react
func Generate(in Input) (map[string][]byte, error) // 상대 경로 → 내용. 파일 쓰기는 호출자가 한다
```

부르는 순서: `ParseDir` → 진단에 check 수준이 없으면(`diagnostic.Generable`) `Check` → 다시 없으면 `react.Generate`.

`react.Input`은 호출자(yongol)가 채운다: 사이트, op 표, OpenAPI 원문, 패키지 이름, 인증 설정, style.css, `Head`, `Packages`. `Head`는 `index.html`의 `<head>`에 넣는 문서 정보다. `Packages`(npm 패키지 이름 → 버전 범위)는 컴포넌트 `.tsx`가 쓰는 패키지로, `package.json`의 `dependencies`에 고정 의존성과 함께 이름순으로 들어간다. 생성 앱이 이미 쓰는 패키지(`react`, `vite` 같은 고정 `dependencies`·`devDependencies`)와 같은 이름이나 빈 이름이면 `Generate`가 오류를 낸다.

| 필드 | 태그 |
|---|---|
| `Title` | `<title>`, `og:title`. 비면 `Name` |
| `Description` | `<meta name="description">`, `og:description`. 비면 없음 |
| `Icons []HeadLink` | `<link rel href type sizes>`를 이 순서로(파비콘, apple-touch-icon 등). `type`·`sizes`는 비면 뺀다 |
| `Manifest` | `<link rel="manifest">`. 비면 없음 |
| `Image *HeadImage` | `og:image`(주소 그대로), `og:image:width`·`og:image:height`, `twitter:card=summary_large_image`. nil이면 없음 |

값은 HTML 이스케이프해 넣는다. 링크가 가리키는 파일(아이콘, 매니페스트, 이미지)은 stml이 만들지 않는다. 호출자가 앱의 `public/`에 넣는다(yongol은 `metadata.logo`·`metadata.images`에서 만든다).

진단 코드는 `STP-NNN`(파싱, check), `STV-NNN`(단독 검사, check), `STL-NNN`(lint)이다. 옛 STML에서 뜻이 남은 코드는 번호를 그대로 쓰고, 뜻이 없어진 코드는 `codes.yaml`에 `retired: true`로 남아 번호를 다시 쓰지 않는다.

## CLI

명령 계약은 [OpenCLI](yongol/cli/api/opencli.yaml), 실행 순서와 중단 조건은 [한국어 업무](yongol/cli/services/app)에 있다. `go:embed` 리소스 복사를 지원하는 용골로 새 출력 경로에 생성한다.

```sh
yongl check yongol
yongl gen yongol artifacts
go build -C artifacts/backend -o ../../stml ./cmd/stml
./stml --help
./stml parse specs/frontend
./stml validate specs/dummy-study
./stml gen specs/dummy-study artifacts/dummy-study/frontend
```

| 명령 | 입력과 결과 |
|---|---|
| `parse [dir]` | 화면 폴더를 읽어 페이지 배열을 JSON으로 출력한다. 기본값은 `specs/frontend`다. |
| `validate [dir]` | 프로젝트의 `frontend`를 읽고 단독 검사한다. 기본 프로젝트는 `specs/dummy-study`다. |
| `gen [dir] [out]` | 같은 검사를 통과해야 React 파일을 쓴다. 기본 출력은 `artifacts/dummy-study/frontend`다. 같은 경로의 파일을 덮어쓴다. |

경로 기본값은 옛 CLI와 같다. 입력 문법은 현행 STML을 사용한다. 예시는 직접 준비한 프로젝트 경로로 바꿔서 실행한다. 진단은 표준 오류에 쓰고 check 오류가 하나라도 있으면 실패한다. lint는 생성을 막지 않는다. 단독 생성은 API 호출이 없는 화면용이다. `data-fetch`·`data-action` 등 API 연동이나 인증·스타일 설정이 필요하면 용골 프로젝트에서 생성한다.

## 단독 검사 규칙

`Check`는 [한글 TANGDOWN 사안](yongol/cli/services/stml)에서 생성한 코드를 실행한다. 활성 STV·STL 진단 하나에 문서 하나가 대응한다. Go는 HTML과 계약을 읽고 키의 쓰임과 경로, 참조 대상을 수집해 사안에 넘긴다. 판정 후 원본 위치와 진단 문구를 붙인다. 파싱 진단과 React 생성은 Go가 담당한다.

공개 Go 경로 `stml`, `stml/react`는 [실제 구현](yongol/cli/custom/pkg)의 타입 별칭과 함수 진입점을 제공한다. 진단 타입은 `github.com/tangine/tangstd/go/pkg/diagnostic`의 것이다. 용골이 CLI를 먼저 만들지 않고도 STML을 불러올 수 있도록 생성된 사안도 라이브러리에 포함한다. 35개 사안을 수정할 때는 저장소 루트에서 Tangdown v1.0.1로 명세를 검사하고 내부 패키지를 재생성한다.

```sh
tangdown check md yongol/cli/services/stml
tangdown gen yongol/cli/services/stml -t go -o yongol/cli/custom/pkg/policy
GOWORK=off go test ./...
```

생성된 Go 파일도 함께 커밋한다. 라이브러리 사용자는 검사할 때 별도 실행 파일을 설치할 필요가 없다. STML을 사용하는 용골과 의존성 순환이 생기지 않도록 생성 코드는 `tangstd/expression`과 `tangine`만 불러온다.

## 개발

```sh
GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...
```

- 직접 작성하는 Go 파일은 filefunc 꼴이다(파일 하나에 func 하나 또는 type 하나, `//ff:func`·`//ff:type`·`//ff:what` 주석). 어휘는 [codebook.yaml](codebook.yaml).
- `codes_gen.go`는 `diagnostic.GenerateCodes("stml", CodeInfos)`의 결과와 같아야 한다(시험이 확인한다).
- `codes.yaml`의 예시(bad·good)와 `GRAMMAR.md`의 `ok` 코드 블록은 시험이 실제로 읽고 검사한다.

## legacy

`legacy/`는 옛 STML(`data-bind`·`data-each`·`data-field` 등 HTML 어휘로 화면을 그리던 꼴)이다. 별도 `go.mod`를 가져 뿌리 모듈의 빌드·시험에 끼지 않는다. `legacy/yongol-pkg-stml/`은 yongol에 있던 옛 STML 패키지 사본으로, 새 구현이 파서·진단 코드·시험 꼴을 옮겨 올 때 참고했다. 새 코드는 legacy를 import하지 않는다.

## 라이선스

STML은 [MIT 라이선스](LICENSE)로 배포한다. Go 의존성의 저작권 고지와 라이선스 원문은 [NOTICE](NOTICE)에 수록했다.
