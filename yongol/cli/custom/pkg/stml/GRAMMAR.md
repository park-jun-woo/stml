# STML 문법서

STML은 화면 배선 SSOT다. HTML 뼈대 요소와 `data-*` 속성으로 페이지·레이아웃·사이트맵, 그리고 화면 ↔ OpenAPI op ↔ 컴포넌트 사이의 값 흐름(`ctx`)을 선언한다. 글자·입력·목록처럼 화면에 그려지는 것은 모두 사용자가 쓰는 React 컴포넌트(`components/<name>.tsx`)가 그리고, STML은 그 컴포넌트에 무엇을 넘기고 무엇을 받는지만 적는다.

- 읽기: `stml.ParseDir(<프런트 폴더>)` — 페이지·레이아웃·사이트맵·컴포넌트 계약을 읽는다. 문법 오류는 `file:line:col` 진단(STP-*)이다.
- 검사: `stml.Check(site)` — OpenAPI·style.css 없이 할 수 있는 검사(STV-* check, STL-* lint). OpenAPI op·스키마, style.css 클래스, features 대조는 yongol이 한다.
- 생성: `react.Generate` — Vite + React + TypeScript 프로젝트(§11).
- 진단 코드 목록과 설명은 `stml.CodeInfos`(`codes.yaml`)에 있다.

세 원칙:

- **그리지 않는다.** 페이지·레이아웃에는 뼈대 요소와 컴포넌트 자리만 있다. 글자·입력·목록·조건 표시는 컴포넌트가 한다.
- **값은 `ctx`로만 흐른다.** op 호출·컴포넌트의 입력은 `data-in`, 결과·이벤트는 `data-out`이 `ctx` 키에 쓴다. 다른 통로(옛 `data-bind`, `data-field`, `data-param-*` …)는 없다.
- **조용히 버리지 않는다.** 모르는 요소·속성·값, 놓일 수 없는 자리, 아무도 쓰지 않는 키는 모두 진단이다.

## 1. 파일 위치

프런트 폴더 하나가 사이트 하나다: `<specs>/frontend/`, 다중 도메인이면 `<specs>/frontend/<domain>/`마다 따로.

| 경로 | 종류 | 이름 |
|---|---|---|
| `*.html` | 페이지(화면 하나) | 파일 이름(확장자 뺌) = 페이지 이름, `^[a-z0-9][a-z0-9_-]*$` |
| `layouts/*.html` | 레이아웃(화면 틀) | 파일 이름 = 레이아웃 이름, 규칙 같음 |
| `sitemap.html` | 사이트맵(메뉴, 접근·레이아웃 상속, 첫 화면) | 고정. 없어도 된다 |
| `components/<name>.yaml` | 컴포넌트 계약(§8) | `<name>`은 kebab-case `^[a-z][a-z0-9]*(-[a-z0-9]+)*$` |
| `components/<name>.tsx` | 컴포넌트 구현(사람이 쓴다, 내용은 읽지 않는다) | 계약과 같은 이름. 함수 이름은 PascalCase(`post-view` → `PostView`) |
| `components/_<name>.ts`, `components/_<name>.tsx` | 공유 모듈(여러 구현이 같이 쓰는 도우미, 내용은 읽지 않는다) | `_`로 시작. 계약이 없다(§8) |

- 이름이 규칙에 맞지 않는 파일(`PostView.html`, `components/PostView.yaml`)은 STP-009.
- 다른 하위 폴더의 `.html`(`old/x.html`, `layouts/sub/x.html`), `components/`의 다른 파일, 계약 없는 `.tsx`(`_`로 시작하는 공유 모듈은 빼고)는 읽지 않고 STP-010으로 알린다.
- 읽을 수 없는 폴더·파일은 STP-001.

## 2. 파일 공통 문법

- HTML 조각이다. `<!DOCTYPE>`·`<html>`·`<head>`·`<body>`를 쓰지 않는다.
- **닫는 태그를 꼭 쓴다.** 브라우저처럼 저절로 닫지 않는다. 빈 요소는 `<slot data-outlet></slot>` 또는 `<slot data-outlet/>`(STP-002).
- 페이지·레이아웃은 **뿌리 요소가 정확히 하나**다(STP-009).
- **글자를 쓰지 않는다.** 페이지·레이아웃에는 공백 말고 글자가 없다(STP-011). 문구는 컴포넌트가 그리고, 고정 문구는 `data-in` 리터럴로 넘긴다. 사이트맵 `<li>`의 라벨만 글자다.
- 속성 이름은 소문자로 읽는다. 한 요소에 같은 속성 두 번은 STP-008.
- 값 없는 속성(`data-outlet`, `data-nav`, `data-sitemap`, `data-entry`, `data-index`)은 이름만 쓴다. 값을 주면 STP-007.
- 주석은 읽지 않는다.

## 3. 요소와 종류

허용 요소(이 밖은 STP-003):

| 파일 | 요소 |
|---|---|
| 페이지·레이아웃 | `main section article aside header footer nav form div search dialog ul li` |
| 레이아웃만 | `slot`(`data-outlet`과만) |
| `sitemap.html` | `nav ul li a` |

페이지·레이아웃 요소는 종류가 하나다:

| 종류 | 표시 | 뜻 |
|---|---|---|
| fetch | `data-fetch="Op"` | OpenAPI GET 호출. `data-in` → 경로·쿼리 매개변수, 응답 본문 → `data-out` |
| action | `data-action="Op"` | OpenAPI 비-GET 호출. `data-in` → 경로 매개변수·요청 본문, 응답 본문 → `data-out` |
| component | `data-component="name"` | 컴포넌트. `data-in` → props, 이벤트 → `data-out` |
| outlet | `<slot data-outlet>` | 레이아웃에서 페이지가 그려지는 곳 |
| 뼈대 | 위 표시가 없는 요소 | 태그와 `class`만 |

- 한 요소에 `data-fetch`·`data-action`·`data-component` 중 둘 이상은 STV-056. 둘째 호출이나 컴포넌트는 자식 요소에 둔다.
- 어떤 종류든 자식을 가질 수 있다(컴포넌트의 자식은 `children`으로 넘어간다). 중첩에는 뜻이 없다: `ctx`는 페이지(레이아웃) 하나에 하나다.
- `<slot>`은 레이아웃의 `data-outlet`으로만 쓴다(STV-009).

## 4. 속성

| 속성 | 자리 | 값 |
|---|---|---|
| `class` | 페이지·레이아웃의 모든 요소 | 공백 목록. style.css의 컴포넌트 클래스 이름(kebab). Tailwind 유틸리티·임의 값·변형 접두는 STP-007 |
| `data-route` | 페이지 뿌리 | 경로 `/`, `/posts`, `/posts/:PostID`. 없으면 `/<페이지 이름>` |
| `data-layout` | 페이지 뿌리, 사이트맵 블록 | 레이아웃 이름 |
| `data-access` | 페이지 뿌리, 사이트맵 블록·항목 | `auth` \| `guest` \| `public` |
| `data-roles` | 페이지 뿌리, 사이트맵 블록·항목 | 쉼표 목록(역할 이름) |
| `data-feature` | 페이지 뿌리 | features.yaml 기능 이름(snake_case) |
| `data-fetch`, `data-action` | 요소 하나 | operationId(PascalCase) |
| `data-component` | 요소 하나 | 컴포넌트 이름(kebab-case) |
| `data-in` | fetch·action·component | in 블록(§5) |
| `data-out` | fetch·action·component | out 블록(§5) |
| `data-invalidates` | action | 공백 목록. 사이트 어딘가의 `data-fetch` op |
| `data-redirect` | action | 페이지 이름(경로 마디가 없는 페이지). 성공하면 그 페이지로 간다 |
| `data-link` | component | 공백 목록. 페이지 이름. 생성기가 `links` prop(`{페이지 이름: 경로}`)을 넘긴다 |
| `data-nav` | 레이아웃 안 component | 값 없음. 생성기가 사이트맵 메뉴를 `menu` prop으로 넘긴다 |
| `data-logout` | 레이아웃 안 component | operationId. 생성기가 `onLogout` prop을 넘긴다(op 호출 → 세션 지움 → 진입 첫 화면) |
| `data-outlet` | 레이아웃의 `<slot>` | 값 없음. 레이아웃마다 정확히 하나(STV-032) |

- 페이지 속성(`data-route`, `data-layout`, `data-access`, `data-roles`, `data-feature`)은 페이지 뿌리에만 쓴다. 안쪽 요소나 레이아웃에 쓰면 STV-001.
- 자리가 틀린 속성(뼈대 요소의 `data-in`, fetch의 `data-redirect`, 페이지의 `data-nav` …)은 STV-002.
- 값의 꼴이 틀리면 STP-007, 사이트맵 속성(`data-page` 등)을 페이지에 쓰거나 그 반대는 STP-006.
- `data-*` 말고 STML이 읽는 HTML 속성은 `class`와 사이트맵 `<a>`의 `href`뿐이다. `id`, `style`, `on*` 등은 STP-004.
- 옛 어휘와 모르는 `data-*`는 STP-005다. 진단 문구가 대신 쓸 것을 알려 준다(§12).

## 5. data-in과 data-out

값은 **바깥 작은따옴표, 안 큰따옴표**로 쓴다: `data-in='{id: ctx["route"]["PostID"]}'`. 블록 문법은 TANGDOWN의 입력·출력 블록(`with {…}`, `into {…}`)과 같고, 키워드만 `맥락` 대신 `ctx`다.

### in 블록

```
{이름: 값, 이름: 값, …}
```

- 이름은 따옴표 없이 쓴다. 글자·숫자·`_`·`-`로 되고, 글자나 `_`로 시작하며 `-`로 끝나지 않는다(`id`, `post_id`, `display-name`, `이름`).
- 값은 셋 중 하나다.
  - ctx 참조: `ctx["k"]` 또는 `ctx["k"]["s"]`(두 단까지, 빈 키 없음, 키 안 이스케이프 없음).
  - JSON 리터럴: `"글자"`, `12`, `-1.5`, `true`, `false`, `null`.
  - 중첩: 블록 안에 객체·배열 한 단, 배열 안에 객체 한 단 더. 중첩 객체 안은 스칼라(참조·리터럴)만, 배열 안은 스칼라나 객체, 그 객체 안은 스칼라만.
- fetch: 이름 = 경로·쿼리 매개변수. action: 이름 = 경로 매개변수와 요청 본문 필드. component: 이름 = prop.
- **action만** 블록 대신 맨 참조 하나를 쓸 수 있다: `data-in='ctx["draft"]'`. 이벤트 값 전체를 요청 본문으로 보낸다는 뜻이다. 그 키는 이벤트 키여야 하고, 계약이 있으면 그 이벤트 스키마는 `type: object`나 `$ref`여야 한다(STV-049).
  - op에 요청 본문이 없으면 맨 참조의 이벤트 값은 action을 실행하는 계기로만 쓰이고 보내지 않는다: `data-action="DeleteAccount" data-in='ctx["delete-click"]'`. op에 본문이 있는지와의 대조는 yongol(st-oa)이 한다.

### out 블록

```
{결과이름: ctx["k"], …}      또는      ctx["k"]
```

- 값은 ctx 참조만이다(STP-013).
- fetch·action: 결과이름 = 응답 본문(2xx)의 필드, 맨 참조 꼴은 응답 본문 전체. component: 결과이름 = 이벤트 이름(맨 참조 꼴은 쓰지 않는다).
- 쓰는 경로는 한 단 `ctx["k"]`다. 두 단은 예약 키 예외(§6)뿐이다(STV-045).
- 같은 경로를 두 번, 또는 겹치는 경로(`ctx["a"]`와 `ctx["a"]["b"]`)를 쓰면 STP-014.

### 바른 예

```html
<main data-route="/posts/:PostID">
  <article data-fetch="GetPost" data-in='{PostID: ctx["route"]["PostID"]}' data-out='ctx["post"]'></article>
  <article data-component="post-view" data-in='{post: ctx["post"], heading: "글", tags: ["새 글", ctx["query"]["tag"]]}'></article>
</main>
```

### 틀린 예

| 쓴 것 | 진단 | 까닭 |
|---|---|---|
| `data-in="{id: ctx['route']['PostID']}"` | STP-012 | 바깥은 `'`, 안은 `"` |
| `data-in='{}'`, `data-in='{a: 1,}'` | STP-012 | 빈 블록, 끝 쉼표 |
| `data-in='{a: ctx["x"]["y"]["z"]}'` | STP-012 | 참조는 두 단까지 |
| `data-in='{"a": 1}'` | STP-012 | 이름에 따옴표를 쓰지 않는다 |
| `data-fetch="ListPosts" data-in='ctx["query"]'` | STP-013 | fetch in은 이름을 단다 |
| `data-out='{post: "x"}'` | STP-013 | out 값은 참조만 |
| `data-in='{a: {b: {c: 1}}}'` | STP-013 | 중첩이 너무 깊다 |
| `data-in='{q: ctx["query"]["q"], q: 1}'` | STP-014 | 같은 이름 두 번 |
| `data-out='{a: ctx["x"], b: ctx["x"]}'` | STP-014 | 같은 경로 두 번 |
| `data-out='{total: ctx["stats"]["total"]}'` | STV-045 | 쓰는 경로는 한 단 |
| `data-action="DeleteAccount"`(`data-in` 없음) | STV-049 | 본문 없는 action도 실행 계기인 이벤트 키를 읽는다: `data-in='ctx["delete-click"]'` |
| `data-action="CreatePost" data-in='ctx["q"]'`, `ctx["q"]`를 쓰는 이벤트가 `{type: string}` | STV-049 | 맨 참조로 보내는 이벤트는 `type: object`나 `$ref`다. 스칼라 이벤트는 이름을 달아 읽는다: `data-in='{title: ctx["q"]}'` |

## 6. ctx와 예약 키

`ctx`는 페이지 하나(레이아웃이면 그 레이아웃 하나)에 하나다. 페이지와 그 레이아웃은 키를 나누지 않는다.

| 예약 키 | 읽기 | 쓰기 |
|---|---|---|
| `route` | `ctx["route"]["Param"]` — 페이지 경로 마디. 레이아웃에서는 못 읽는다 | 못 쓴다 |
| `query` | `ctx["query"]["name"]` — URL 쿼리(글자) | 컴포넌트 이벤트만 `ctx["query"]["name"]`에(URL 쿼리를 바꾼다) |
| `current-claim` | `ctx["current-claim"]["field"]` — 로그인 사용자 클레임(access 토큰) | 못 쓴다 |
| `carry` | `ctx["carry"]["name"]` — 앞 화면이 넘긴 값. 레이아웃에서는 못 읽는다 | `data-redirect`가 있는 action의 out만 `ctx["carry"]["name"]`에(이동하는 페이지로 넘긴다) |
| `env` | `ctx["env"]["NAME"]` — 빌드 값(`VITE_NAME`) | 못 쓴다 |
| `session` | 못 읽는다 | action out만 `ctx["session"]["field"]`에. 인증 토큰 저장(필드 이름 대조는 yongol) |

- 예약 키는 맨 키(`ctx["route"]`)로 읽거나 쓰지 않는다. 마디·필드 하나를 고른다(STV-045, STV-046).
- 화면이 URL의 `?user_code=abc`를 표시한다면 컴포넌트에 `data-in='{code: ctx["query"]["user_code"]}'`를 적는다. `code`는 컴포넌트의 prop 이름이고 `user_code`는 URL에서 그대로 찾을 키다. React는 `searchParams.get("user_code")`로 읽는다. 생략하면 값이 `undefined`이고 `?user_code=`라면 빈 문자열이다. `data-out`으로 쿼리를 바꾸는 것은 읽기가 아니다.
- 용골에서 HTTP 화면의 요청 계약은 OpenAPI의 해당 GET에 둔다. 허용 이름·타입·길이·필수 여부를 화면의 별도 쿼리 목록으로 반복하지 않는다. STML 단독 검사는 참조 문법을 검사하고 OpenAPI와의 대조는 용골이 맡는다.
- 예약 키가 아닌 키는 같은 페이지(레이아웃) 안의 요소가 `data-out`으로 쓴다. 문서 순서는 상관없다(읽는 요소가 쓰는 요소보다 위에 있어도 된다).
  - **응답 키**: fetch·action이 쓴 키. 값과 상태(불러오는 중·오류)가 함께 들어 있다. 쓰는 요소는 하나다(STV-047). action 뒤에 fetch를 다시 읽으려면 그 키를 덮지 말고 `data-invalidates`에 fetch op를 적는다.
  - **이벤트 키**: 컴포넌트만 쓴 키. 사용자 행동이다. 쓰는 컴포넌트 하나, 읽는 action 하나다(STV-048). 생성 코드에서는 콜백이 되고 사라진다.
- action은 이벤트 키를 정확히 하나 읽는다. 그 이벤트가 action을 실행한다(STV-049). 요청 본문이 없는 op도 같다: 맨 참조 `data-in='ctx["delete-click"]'`로 계기를 읽고, 이벤트 값은 보내지 않는다(§5). 로그아웃은 action이 아니라 `data-logout`이다.

## 7. 검사 목록

| 묶음 | 검사 | 코드 |
|---|---|---|
| 자리 | 페이지 속성이 뿌리 밖·레이아웃에 | STV-001 |
| | 속성이 맞지 않는 요소에(`data-nav`·`data-logout`은 레이아웃 안 컴포넌트만) | STV-002 |
| | `data-fetch`·`data-action`·`data-component` 둘 이상 | STV-056 |
| | `data-outlet` 없는 `<slot>` | STV-009 |
| | 레이아웃의 `data-outlet`이 없거나 둘 이상 | STV-032 |
| 키 | 아무도 쓰지 않는 키를 읽음 | STV-044 |
| | 쓰면 안 되는 경로에 씀(두 단, 예약 키 예외 밖) | STV-045 |
| | 예약 키를 잘못 읽음(`session`, 레이아웃의 `route`, 맨 예약 키) | STV-046 |
| | `carry`를 redirect action 밖에서 쓰거나, 레이아웃에서 읽거나, 아무 redirect도 넘기지 않는 이름을 읽음 | STV-018 |
| | 응답 키를 둘 이상이 씀 | STV-047 |
| | 이벤트 키의 쓰는 컴포넌트·읽는 action이 하나씩이 아님 | STV-048 |
| | action이 읽는 이벤트 키가 하나가 아님, 맨 참조 in이 이벤트 키가 아니거나 계약에서 object·`$ref`가 아닌 이벤트 | STV-049 |
| | 이벤트 없이 도는 키 사슬 | STV-050 |
| | 아무도 읽지 않는 응답 키(lint) | STL-013 |
| 경로 | 두 페이지가 같은 경로 | STV-027 |
| | 경로에 없는 `ctx["route"]["X"]`를 읽음 | STV-028 |
| | 경로 마디를 아무도 읽지 않음(lint) | STL-007 |
| | `data-link`·`data-redirect`가 없는 페이지를 가리킴 | STV-029, STV-031 |
| | `data-redirect` 대상에 경로 마디 | STV-030 |
| | `data-invalidates`가 사이트 어디서도 fetch하지 않는 op | STV-051 |
| 레이아웃 | `data-layout`이 없는 레이아웃을 가리킴 | STV-034 |
| | 쓰이지 않는 레이아웃(lint) | STL-010 |
| | 역할이 있는데 접근이 auth가 아님 | STV-024 |
| 사이트맵 | 없는 페이지, 항목 꼴, 같은 페이지 두 번, `data-index` 둘 | STV-037 ~ STV-040 |
| | 그룹 라벨 없음(lint) | STL-008 |
| 컴포넌트 | 계약 없음, `.tsx` 없음 | STV-052, STV-025 |
| | 계약에 없는 prop, 빠진 필수 prop, 계약에 없는 이벤트 | STV-053, STV-054, STV-055 |
| | 쓰이지 않는 계약(lint) | STL-014 |
| 계약 파일 | YAML 문법, 모르는 키, 값 꼴 | STP-015 |
| | 스키마 형, `$ref`, `required` | STP-016 |

STP(파싱) 진단이 있는 사이트는 검사하지 않는다. STV는 생성을 막고 STL은 권고다.

## 8. 컴포넌트 계약

`components/<name>.yaml`은 컴포넌트가 받는 prop(`data-in` 이름)과 내보내는 이벤트(`data-out` 이름)를 적는다.

```yaml
props:                 # prop 이름 → 스키마
  post:
    $ref: "#/components/schemas/Post"   # OpenAPI 스키마(풀이·대조는 yongol)
  heading:
    type: string
required: [post]       # 필수 prop
events:                # 이벤트 이름 → 실어 보내는 값의 스키마
  submit:
    type: object
    properties:
      body: {type: string}
    required: [body]
```

- 최상위 키는 `props`, `required`, `events`뿐이다(모두 없어도 된다). 이름 규칙은 블록 이름과 같다.
- 스키마 키: `type`(`string integer number boolean object array`), `$ref`(`#/components/schemas/<Name>`만), `properties`, `required`, `items`, `enum`, `nullable`, `format`, `description`. `$ref`와 `type`은 같이 쓰지 않는다.
- 이벤트 스키마는 어떤 형이든 된다(스칼라·배열 포함). action이 맨 참조 `data-in`으로 읽는 이벤트만 `type: object`나 `$ref`다(STV-049). 쿼리에 쓰는 이벤트는 스칼라다(`search: {type: string}`).
- `links`(`data-link`), `menu`(`data-nav`), `onLogout`(`data-logout`), `children`(자식 요소)은 생성기가 넘기므로 계약에 적지 않는다.

공유 모듈: 여러 구현이 같이 쓰는 도우미(형식 함수, 작은 UI 조각 등)는 `components/_<name>.ts`나 `components/_<name>.tsx`에 둔다.

- 이름이 `_`로 시작하는 `.ts`·`.tsx`만 공유 모듈이다. 계약을 요구하지 않는다(STP-010에서 빠진다). 내용은 읽지 않는다.
- 컴포넌트가 아니다. `data-component="_ui-kit"`는 이름이 kebab-case가 아니라 STP-007, `components/_ui-kit.yaml`은 계약 이름이 kebab-case가 아니라 STP-009다.
- 구현은 같은 폴더의 상대 경로로 가져온다(`import { money } from './_format'`). 생성기가 `src/components/`에 같은 이름으로 복사하므로 경로가 그대로 맞는다(§11).

## 9. 사이트맵

```html
<nav data-sitemap data-layout="app" data-access="auth">
  <ul>
    <li data-page="profile" data-index>내 정보</li>
    <li>더 보기
      <ul><li data-page="activity">활동</li></ul>
    </li>
    <li><a href="https://help.example.com">도움말</a></li>
  </ul>
</nav>
<nav data-sitemap data-entry data-access="guest">
  <ul><li data-page="login" data-index>로그인</li></ul>
</nav>
```

- 맨 위는 `<nav data-sitemap>` 블록들, 그 안에 `<ul>`, 그 안에 `<li>` 항목이다(STP-009).
- 블록 속성: `data-layout`, `data-access`, `data-roles`, `data-entry`(값 없음, 로그인 전 진입 블록).
- 항목은 셋 중 하나다(STV-038): 페이지(`data-page`), 바깥 링크(`<a href>`), 그룹(라벨 글자와 `<ul>`, 라벨이 없으면 STL-008).
- 페이지 항목 속성: `data-index`(값 없음), `data-menu="false"`(메뉴에 안 보임), `data-icon`(kebab), `data-access`, `data-roles`.
- 페이지의 접근·역할·레이아웃은 페이지 뿌리 → 항목 → 조상 그룹 → 블록 순으로 처음 적힌 값이다. 사이트맵에 없는 페이지는 뿌리 값만 쓴다.
- `data-entry` 블록의 `data-index`는 로그인 전 첫 화면, 다른 블록의 `data-index`는 로그인 뒤 첫 화면이다. 각각 하나이고, 경로 마디가 없는 페이지다(STV-040). `/`는 로그인 상태에 따라 둘 중 하나로 간다.
- 한 페이지는 사이트맵에 한 번만 나온다(STV-039).

## 10. 전체 예

아래 블록들은 프런트 폴더 하나다(시험 `TestGrammar`가 그대로 읽고 검사해 진단이 하나도 없음을 확인한다).

레이아웃: 메뉴(`data-nav`)와 로그아웃(`data-logout`)을 그리는 머리 컴포넌트, 페이지가 그려지는 outlet.

```html ok frontend/layouts/app.html
<div class="app-shell">
  <header data-component="app-header" data-nav data-logout="Logout" data-in='{name: ctx["current-claim"]["name"]}'></header>
  <main class="app-body"><slot data-outlet></slot></main>
</div>
```

사이트맵: 로그인 뒤 블록(레이아웃 `app`, auth)과 진입 블록(guest).

```html ok frontend/sitemap.html
<nav data-sitemap data-layout="app" data-access="auth">
  <ul>
    <li data-page="post-list" data-index data-icon="list">글 목록</li>
    <li data-page="post-new">새 글</li>
    <li data-page="post-detail" data-menu="false">글</li>
  </ul>
</nav>
<nav data-sitemap data-entry data-access="guest">
  <ul><li data-page="login" data-index>로그인</li></ul>
</nav>
```

로그인: 폼 이벤트(`ctx["login"]`)가 action을 실행하고, 응답의 토큰은 `session`에, 결과는 폼으로 돌아간다.

```html ok frontend/login.html
<main data-route="/login">
  <form data-component="login-form" data-in='{result: ctx["login-result"], support: ctx["env"]["SUPPORT_EMAIL"]}' data-out='{submit: ctx["login"]}'></form>
  <section data-action="Login" data-in='ctx["login"]' data-out='{access_token: ctx["session"]["access"], refresh_token: ctx["session"]["refresh"], user: ctx["login-result"]}'></section>
</main>
```

글 목록: 검색 이벤트가 URL 쿼리를 바꾸고, fetch가 그 쿼리를 읽는다. 새 글 화면이 넘긴 `carry`도 읽는다.

```html ok frontend/post-list.html
<main data-route="/posts">
  <section data-fetch="ListPosts" data-in='{q: ctx["query"]["q"]}' data-out='ctx["posts"]'></section>
  <section data-component="post-list" data-link="post-detail post-new" data-in='{posts: ctx["posts"], q: ctx["query"]["q"], created: ctx["carry"]["created-title"]}' data-out='{search: ctx["query"]["q"]}'></section>
</main>
```

글 하나: 경로 마디로 글을 읽고, 댓글 action이 성공하면 `GetPost`를 다시 읽는다.

```html ok frontend/post-detail.html
<main data-route="/posts/:PostID">
  <article data-fetch="GetPost" data-in='{PostID: ctx["route"]["PostID"]}' data-out='ctx["post"]'></article>
  <article data-component="post-view" data-in='{post: ctx["post"]}'></article>
  <form data-component="comment-form" data-in='{result: ctx["comment-result"]}' data-out='{submit: ctx["comment"]}'></form>
  <section data-action="CreateComment" data-in='{PostID: ctx["route"]["PostID"], body: ctx["comment"]["body"]}' data-invalidates="GetPost" data-out='ctx["comment-result"]'></section>
</main>
```

새 글: 이벤트 값 전체를 요청 본문으로 보내고, 성공하면 목록으로 가며 제목을 넘긴다.

```html ok frontend/post-new.html
<main data-route="/posts/new">
  <form data-component="post-form" data-out='{submit: ctx["draft"]}'></form>
  <section data-action="CreatePost" data-in='ctx["draft"]' data-redirect="post-list" data-out='{title: ctx["carry"]["created-title"]}'></section>
</main>
```

계약:

```yaml ok frontend/components/app-header.yaml
props:
  name: {type: string}
```

```yaml ok frontend/components/login-form.yaml
props:
  result: {type: object}
  support: {type: string}
events:
  submit:
    type: object
    properties:
      email: {type: string}
      password: {type: string}
    required: [email, password]
```

```yaml ok frontend/components/post-list.yaml
props:
  posts:
    $ref: "#/components/schemas/PostPage"
  q: {type: string}
  created: {type: string}
required: [posts]
events:
  search: {type: string}
```

```yaml ok frontend/components/post-view.yaml
props:
  post:
    $ref: "#/components/schemas/Post"
required: [post]
```

```yaml ok frontend/components/comment-form.yaml
props:
  result: {type: object}
events:
  submit:
    type: object
    properties:
      body: {type: string}
    required: [body]
```

```yaml ok frontend/components/post-form.yaml
events:
  submit:
    type: object
    properties:
      title: {type: string}
      body: {type: string}
    required: [title, body]
```

구현(`.tsx`)은 STML이 읽지 않지만 계약마다 있어야 한다(STV-025). 생성된 형을 가져다 쓴다(§11).

```tsx ok frontend/components/post-view.tsx
import type { PostViewProps } from '../stml/contracts';
import { shortTitle } from './_format';
export function PostView({ post }: PostViewProps) {
  if (post.pending) return <p>불러오는 중</p>;
  return <h1>{shortTitle(post.data?.title)}</h1>;
}
```

공유 모듈(§8)은 계약 없이 둔다.

```ts ok frontend/components/_format.ts
export function shortTitle(title: string | undefined): string {
  return (title ?? '').slice(0, 40);
}
```

```tsx ok frontend/components/app-header.tsx
export function AppHeader() { return null }
```

```tsx ok frontend/components/login-form.tsx
export function LoginForm() { return null }
```

```tsx ok frontend/components/post-list.tsx
export function PostList() { return null }
```

```tsx ok frontend/components/comment-form.tsx
export function CommentForm() { return null }
```

```tsx ok frontend/components/post-form.tsx
export function PostForm() { return null }
```

## 11. React로 옮기기

`react.Generate`는 사이트 하나와 OpenAPI op 목록으로 Vite + React 19 + TypeScript 프로젝트를 만든다(`react-router` v7, `@tanstack/react-query`, `openapi-fetch`).

| STML | 생성 코드 |
|---|---|
| 페이지·레이아웃 | `src/pages/<Pascal>Page.tsx`, `src/layouts/<Pascal>Layout.tsx`. 레이아웃은 부모 경로, outlet은 `<Outlet/>` |
| 사이트맵 접근 | 경로 가드: auth는 로그인 안 했으면 진입 첫 화면으로, guest는 로그인했으면 첫 화면으로, roles는 클레임으로 |
| `ctx["route"]`, `ctx["query"]`, `ctx["current-claim"]`, `ctx["carry"]`, `ctx["env"]` | `useParams()`, `useSearchParams()`, `useClaims()`, `useLocation().state`, `import.meta.env.VITE_*` |
| fetch | `useQuery({queryKey: [op, args], …, enabled: 입력이 다 있을 때})` |
| action | `useMutation(…)`. 성공하면 세션 저장 → `invalidateQueries` → `navigate(대상, {state: carry})` |
| 이벤트 키를 읽는 action | 그 이벤트 콜백 prop에서 바로 `mutate(…)` |
| 컴포넌트가 `ctx["query"]`에 씀 | 콜백에서 `setSearchParams` |
| 뼈대 요소 | 같은 태그와 `className` |
| 컴포넌트 | `<Pascal …/>`. `components/<name>.tsx`와 공유 모듈 `components/_<name>.ts(x)`는 `src/components/`로 그대로 복사 |
| style.css | `src/style.css`. 있으면 Tailwind v4로 빌드한다(`tailwindcss`, `@tailwindcss/vite` 플러그인) |

컴포넌트 파일이 따르는 이름 규칙(`src/stml/contracts.ts`가 생성된다):

- 컴포넌트 이름 kebab → Pascal(`login-form` → `LoginForm`), 형 이름 `<Pascal>Props`.
- prop 이름: `-` 뒤 글자를 대문자로(`display-name` → `displayName`), `_`는 그대로. 필수 prop은 필수 필드, 나머지는 `?`.
- prop 형은 언제나 `Slot<T>` = `{ data: T | undefined; pending: boolean; error: ApiError | null }`. 리터럴·route·query 값도 `pending: false`인 Slot이다. `ApiError = { status: number; code?: string; body?: unknown }`(status 0은 네트워크 오류).
- T: `$ref` → `components["schemas"]["Name"]`, object → 객체 형, array → `T[]`, enum → 글자 합집합, nullable → `| null`, integer·number → `number`.
- 이벤트: `on` + 이름 조각마다 첫 글자 대문자(`submit` → `onSubmit`, `revoke-session` → `onRevokeSession`), 형 `(value: T) => void`, 언제나 선택.
- 모든 `<Pascal>Props`에 선택 prop `links?: Record<string, string>`, `menu?: MenuItem[]`, `onLogout?: () => void`, `children?: React.ReactNode`가 있다.
- 컴포넌트는 API를 직접 부르지 않는다. 모든 OpenAPI 호출은 STML의 fetch·action이 한다.

## 12. 옛 어휘 → 새 STML

| 옛 어휘 | 새 STML |
|---|---|
| `data-route`, `data-layout`, `data-access`, `data-roles`, `data-feature`, 레이아웃(`slot data-outlet`, `data-nav`, `data-logout`), 사이트맵 | 남는다. `data-nav`는 값 없이 메뉴를 그리는 컴포넌트에, `data-logout`은 로그아웃 op 이름으로 컴포넌트에 붙는다 |
| `data-component` | 남는다. 예외가 아니라 기본이다 |
| `data-fetch`, `data-action`, `data-invalidates`, `data-redirect`, `data-link` | 남는다. `data-link`는 컴포넌트에 붙어 `links` prop이 된다 |
| `data-param-*`, `data-field`, `data-props`, `data-emit`, `data-redirect-params`, `data-link-params`, `data-link-query` | `data-in`·`data-out`으로 모인다 |
| `data-capture` | action `data-out`의 `ctx["session"]["field"]` |
| `data-carry` | redirect action `data-out`의 `ctx["carry"]["name"]` |
| `data-bind`, `data-format`, `data-each` | 빠진다. 표시와 반복은 컴포넌트가 한다 |
| `data-state`, `data-enabled-when`, `data-outcome` | 빠진다. 판정은 서버 응답 필드나 컴포넌트가 한다. 로그인 뒤 이동은 guest 가드가 한다 |
| `data-on-error`, `data-on-success`, `data-error-field`, `data-treat-as` | 컴포넌트로 간다. action 응답 키에 값·상태·오류가 함께 있다 |
| `<search data-for>`, `data-param`, `data-sort-key`, `data-default-sort` | 컴포넌트 이벤트가 `ctx["query"]["name"]`에 쓰고 fetch가 읽는다 |
| `data-confirm`, `data-confirm-input`, `data-match`, `data-reauth`, `data-trigger`, `data-strip-query`, `data-prefill`, `data-options` | 컴포넌트로 간다. action은 읽는 이벤트 키 하나로 실행된다 |
| `data-reason`, `data-contract`, `data-uses`, `data-label-field`, `data-crumb-field`, `div` 경고, 아일랜드 개념 | 없어진다 |
| 내용 요소(`p`, `span`, `input`, `table`, `img` …)와 글자 | 컴포넌트가 그린다 |
