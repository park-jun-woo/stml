# stml 규칙 목록 (설계 문서)

이 문서가 STML 어휘·단독 규칙의 SSOT다. 구현(`vocabulary.go`·`tags.go`·`formats.go` 등의 표, `rules.go`의 규칙 표, 탐지 함수)은 이 문서를 따른다.
교차 규칙(OpenAPI·features·TANGDOWN·manifest·style·Hurl과 맞대는 것)은 "교차 규칙" 절에 목록만 있고 구현하지 않았다. 생성기는 범위 밖이다("생성기 할 일" 절).

근거: 레거시 `manual-for-ai.md`(STML)·`rulebook.md`(TM-*)·`pkg/parser/stml`, 이 저장소의 `v0.7.56/`,
보완 보고서 `~/2-areas/yongol/2026-12-04-stml-gap-analysis.md`(P1~P15, C1~C19, "정할 것" 1~10)와 부록 `stml/01~03`.

## 무엇인가

STML은 화면 SSOT다. HTML5 의미 태그 + `data-*` 속성으로 화면 구조, 경로, 화면 ↔ op 바인딩, 폼, 행동, 결과·오류 처리를 선언한다.

- **구현이 새지 않는다.** `div`·`style`·`id`·이벤트 처리기는 쓰지 않는다. 겉모습은 `style.css`(Tailwind v4 부분집합)가 정하고, STML은 `class`로 거기 선언된 **컴포넌트 클래스 이름**만 가리킨다.
- **업무 판정은 서버가 한다.** "이 버튼을 보여도 되나"는 화면이 계산하지 않는다. TANGDOWN이 계산해 응답 필드로 내려 주고 STML은 그 필드를 가리킨다(`data-allowed`, `<Op>.can_x` 조건).
- **표현 못 하는 것은 계약 있는 탈출구로.** 아일랜드(`data-component`)는 props·emit·uses를 STML에 적고 내용만 손 React로 격리한다. 화면 전체를 손으로 쓰는 프로젝트는 계약 전용 모드(`data-contract`)로 경계만 선언한다.
- **조용히 버리지 않는다(I1).** 모르는·허용되지 않은 태그·속성·값은 모두 `file:line:col` 진단이다.

## 파일 위치·도메인

| 경로 | 내용 | 종류 |
|---|---|---|
| `<specs>/frontend/*.html` | 페이지 하나에 파일 하나. 파일 이름(확장자 뺀) = 페이지 이름 | page |
| `<specs>/frontend/layouts/*.html` | 레이아웃. 파일 이름 = 레이아웃 이름 | layout |
| `<specs>/frontend/sitemap.html` | 사이트 트리(메뉴·빵부스러기·진입) | sitemap |
| `<specs>/frontend/components/*.tsx` | 아일랜드 컴포넌트(손 React). 이름만 읽는다 | — |

- 다중 도메인은 `<specs>/frontend/<domain>/`가 위 구조를 각각 갖는다(레거시 communy-multi와 같다). `ParseDir`은 디렉터리 하나(= 도메인 하나)를 읽는다.
- 읽는 디렉터리 안의 다른 하위 폴더에 있는 `.html`은 STP-010(읽지 않음)로 알린다.
- `pkg/yongol.Domain.Frontend *stml.Site`(nil = 프런트 없음)가 옛 `STMLPages`·`Layouts`·`Sitemap` 세 필드를 대신한다.

## API

| 이름 | 하는 일 |
|---|---|
| `ParseDir(dir) (*Site, []Diagnostic)` | 프런트 디렉터리 하나: 페이지, `layouts/`, `sitemap.html`, `components/*.tsx` 이름 |
| `ParsePage(file, src)`, `ParseLayout(file, src)`, `ParseSitemap(file, src)` | 파일 하나 |
| `Check(site) []Diagnostic` | 단독 규칙(STV-*·STL-*) 전부, 위치 순 |
| `RoutePath(page)`, `RouteSegments(pattern)` | 페이지 경로(레거시 유도 규칙 그대로)와 그 파라미터 마디 |
| `Page.Root()`, `Site.Page(name)`, `Site.Layout(name)` | 찾기 |
| `CodeInfos() []diagnostic.CodeInfo` | 진단 코드 전부(`codes.yaml`: 요약·옛 코드·설명·예시·고치는 법). `yongl stml codes`, `yongl explain <CODE>` |
| `Grammar` | 문법서 `GRAMMAR.md`(go:embed). `yongl stml grammar` |

모델: `Site{Dir, Pages, Layouts, Sitemap, Components}` → `Page{Name, File, Elements}` → `Element{Tag, Pos, Attrs, Children, Scope, …}`.
모든 `data-*`는 놓인 자리와 상관없이 `Element`의 타입 필드로 읽힌다(자리가 맞는지는 규칙이 본다). 교차 규칙에 필요한 것 — op 이름, 파라미터(`Param{Name, Attr, Source}`), 필드 경로, 쿼리 이름, 오류 상태·코드, 조건식 참조(`Guard.Expr`의 `Source`), 짝 목록(`Binding{From, To}`), 클래스 — 은 모두 위치(`diagnostic.Pos`, 열은 바이트)와 함께 남는다.
`Scope`는 파서가 채우는 바깥 맥락이다: 둘러싼 `data-fetch` op, `data-each` 사슬, `data-action` op, `fieldset data-field` 경로.

## 파싱

- `golang.org/x/net/html` 토크나이저로 토큰 경계를 잡고, 트리는 직접 짓는다. HTML5의 암묵 닫기·재배치를 하지 않는다: **닫는 태그를 꼭 쓴다**(void `input img br hr` 빼고). 비-void 자기 닫힘(`<slot/>`)은 빈 요소로 닫는다(의도한 차이: 브라우저는 무시하지만 STML 작성자의 뜻은 분명하다).
- 속성 이름·값 위치는 토크나이저 규칙을 그대로 따라 직접 스캔한다. 이름은 소문자로, 값은 엔티티를 풀어 둔다. 같은 속성 두 번은 STP-008.
- 주석은 버린다. 단 레거시 `<!-- @override class=… -->`는 STL-001(lint).

### 파싱 진단 (STP-*, `@override`만 STL-001)

STP-*는 모두 check, STL-001만 lint다. 코드 목록·요약·옛 코드(ST-P*, TM-*)·예시는 `codes.yaml`(진단 코드 SSOT, `yongl stml codes`)에 있다. 상수는 `diagnostic.GenerateCodes`가 `codes_gen.go`로 만든다.

## 어휘

### 허용 태그

`main section article aside header footer nav h1~h6 p blockquote address ul ol li dl dt dd table caption thead tbody tfoot tr th td form fieldset legend label input select option textarea button output search dialog details summary a span strong em small time abbr mark code pre figure figcaption img br hr template slot div`.
`div`는 파싱은 되지만 STL-009(lint)이 의미 있는 태그를 권한다(레이아웃 뿌리, 아일랜드·행동·조회 자리는 면제).

### 허용 HTML 속성

| 요소 | 속성 |
|---|---|
| 모든 요소 | `title`, `class`(style.css 컴포넌트 클래스 이름만) |
| `a` | `href`(사이트맵 외부 링크) |
| `img` | `alt`, `src` |
| `input` | `type`(입력 위젯, 닫힌 집합), `placeholder`, `accept`, `value`, `autocomplete`, `readonly`, `multiple` |
| `textarea` | `placeholder`, `readonly` |
| `select` | `multiple` |
| `option` | `value` |
| `button` | `type`(`submit`·`button`) |

`required`·`min`·`max`·`maxlength`·`pattern`은 OpenAPI 요청 스키마의 결정이라 받지 않는다(P04, 조언이 OpenAPI를 가리킨다).

### `class` (사용자 결정: 시각 설정 SSOT = `style.css`)

- 값은 공백으로 나눈 토큰 목록. 토큰마다 `Element.Classes`에 위치와 함께 남는다.
- 토큰은 소문자 kebab(`btn-primary`)이어야 하고, 다음은 STP-007이다: 임의 값(`p-[13px]`), 변형 접두(`hover:x`, `md:x`), Tailwind 유틸리티 낱말(`flex`, `hidden`, `antialiased` …), 유틸리티 이름공간 접두(`p-`, `bg-`, `text-`, `h-`, `grid-` … `utility_classes.go`).
  이름공간 접두를 막는 까닭: 컴포넌트 클래스가 유틸리티 이름과 겹치면 style.css가 그것을 선언할 수 없다(유틸리티를 가린다). 그래서 형식만으로 결정적으로 가를 수 있다.
- "style.css `@layer components`에 선언된 클래스인가"는 교차 규칙 X-CS-01이다.
- 레거시 `class` 4곳(zenflow `opus4_7/{fastapi,nestjs}/frontend/index.html`의 `<html class="h-full">`, `<body class="min-h-full bg-background text-foreground antialiased">`)은 STML이 아니라 생성된 React 셸이다(`html`·`body`도 STML 태그가 아님). 새 규칙에 대면 모든 토큰이 유틸리티로 걸린다.

### 값 원천

| 꼴 | 종류 | 뜻 |
|---|---|---|
| `route.<Name>` | route | 페이지 경로 마디(대소문자 그대로) |
| `item.<field>` | item | 둘러싼 `data-each`의 행 |
| `query.<name>` | query | URL 쿼리(P1; 임시 결정 6) |
| `carry.<name>` | carry | 앞 화면이 `data-carry`로 넘긴 값(P6) |
| `me.<claim>` | me | 로그인 사용자 클레임(P5) |
| `env.<flag>` | env | 빌드 환경 플래그(P5) |
| `<Op>.<field>`, `<Op>.<lifecycle>` | op | 같은 페이지 `data-fetch` 응답 필드·생애주기(P5, P10) |
| `<field>` | field | 둘러싼 응답(또는 action 응답)의 필드 |
| `'text'`, 정수 | literal | 고정값 |

속성마다 받는 종류가 정해져 있다(`vocabulary.go`, `source_forms.go`). 맞지 않으면 P07.

### 조건식 (`data-state`, `data-enabled-when`, `data-outcome`)

```
guard := term (("&&" | "||") term)*
term  := "!"? atom
atom  := "(" guard ")" | ref (op value | "." lifecycle)?
op    := = != < <= > >=        value := 'text' | 수 | 낱말(enum 값, `status=draft`)
lifecycle := loading | error | empty | forbidden | notfound
```

진행 저장소 문법을 따른다(레거시 TM-17은 결합자를 금지했다 → 의도한 차이). 같음은 `=` 하나(레거시 `status=draft`), `==`는 P07로 알려 준다. 맨 참조는 참으로 읽는다. 참조는 원천 규칙대로 분류된다.

### 형식 (`data-format`, P2; 임시 결정 7)

`money money.manwon money.eok money.hangul date datetime relative phone area.pyeong percent bytes mask.rrn label`. `label`은 열거 값 → 라벨 사전(위치 미정, 임시 결정 2).

### 어휘 표

종류: P=페이지, L=레이아웃, S=사이트맵. "출처": 레거시 = 레거시에 있던 것, 보고서 = 보완 보고서 제안에서 더한 것.

| 속성 | 종류 | 값 | 자리 | 출처 |
|---|---|---|---|---|
| `data-route` | P | 경로 패턴(`/posts/:PostID/:Tab?`) | 뿌리 | 레거시 |
| `data-layout` | P | 레이아웃 이름 | 뿌리 | 레거시 |
| `data-access` | P S | `guest` `public` `auth` `pending:<용도>` | 뿌리, 사이트맵 | 보고서 P9 (S는 레거시 data-entry 보완), pending은 정할 것 10 |
| `data-roles` | P S | 역할 목록 | 뿌리, 사이트맵 | 레거시(S), 보고서(P) |
| `data-feature` | P | feature id 목록 | 뿌리 | 보고서 P11 (정할 것 3) |
| `data-contract` | P | 손 React 컴포넌트 이름 | 뿌리 | 보고서 C1 (정할 것 4) |
| `data-fetch` | P | op | 아무 곳(action 안 금지) | 레거시 |
| `data-param-<arg>` | P | 원천 | fetch·action·component | 레거시(원천 종류 확장: query·me·carry·리터럴) |
| `data-each` | P | 필드 경로 | fetch 안·위 | 레거시 |
| `data-bind` | P | 필드 경로 | fetch 안, 표시 요소 | 레거시 |
| `data-format` | P | 형식 | `data-bind`와 함께 | 보고서 P2 |
| `data-state` | P | 조건식 | 아무 곳 | 레거시(문법 확장 P5·P10) |
| `data-allowed` | P | 응답 필드(TANGDOWN 판정) | action | 보고서 P5 (정할 것 1) |
| `data-default-sort` | P | `<key> asc\|desc` | fetch | 보고서 P1 |
| `data-for` | P | 이 페이지 fetch op | `<search>` | 보고서 P1 |
| `data-param` | P | 쿼리 이름 | `<search>` 안 input·select | 보고서 P1 |
| `data-sort-key` | P | 쿼리 값 | fetch 안 `<th>` | 보고서 P1 |
| `data-link-query` | P | `<원천> -> <쿼리>` 목록 | data-link와 함께 | 보고서 P1 |
| `data-action` | P | op | 아무 곳(중첩 금지) | 레거시 |
| `data-field` | P | 요청 필드 | action 안 input·select·textarea·fieldset·아일랜드 | 레거시(fieldset 중첩 P4) |
| `data-min`, `data-max` | P | 개수 | 반복 `fieldset data-field` | 보고서 P4 |
| `data-options`, `data-option-value`, `data-option-label` | P | op, 필드 | `select data-field` | 보고서 P4 |
| `data-invalidates` | P | op 목록 | action | 레거시 |
| `data-redirect` | P | 페이지 이름 또는 `/경로` | action, outcome | 레거시 |
| `data-redirect-params` | P | `<응답필드\|route.X\|query.x> -> <마디>` | redirect와 함께 | 레거시(query는 보고서 P6) |
| `data-capture` | P | `<응답필드> -> auth.token\|refresh\|pending\|claims.<x>` | action | 레거시(`auth.pending` 보고서 P9) |
| `data-prefill` | P | 같은 페이지 fetch op | action | 레거시 |
| `data-enabled-when` | P | 조건식 | action, 입력(data-field) | 레거시(입력 자리는 보고서 P4) |
| `data-confirm` | P | 문구(action) / `""`·`type-match`(dialog) | action, `<dialog>` | 보고서 P8 |
| `data-match` | P | 원천 | `<dialog data-confirm="type-match">` | 보고서 P8 |
| `data-confirm-input` | P | (값 없음) | 확인 dialog 안 input | 보고서 P8 |
| `data-reauth` | P | (값 없음) | action | 보고서 P8 |
| `data-trigger` | P | `load` | action | 보고서 P13 |
| `data-strip-query` | P | 쿼리 이름 목록 | action | 보고서 P13 |
| `data-on-error` | P | (값 없음)=나머지 / `<상태>[:<코드>]` 목록 | action 안 | 레거시(상태별 P7) |
| `data-error-field` | P | 같은 action의 data-field | on-error와 함께 | 보고서 P7 |
| `data-treat-as` | P | `success` | on-error와 함께 | 보고서 P7 (정할 것 5) |
| `data-on-success` | P | (값 없음) | action 안 | 보고서 P6 |
| `data-outcome` | P | `*` / 조건식 | action 안 `<template>` | 보고서 P6 |
| `data-carry` | P | 이름 목록 | action·outcome(페이지 redirect와 함께) | 보고서 P6 |
| `data-link` | P L | 페이지 이름 | 아무 곳 | 레거시 |
| `data-link-params` | P L | `<item.x\|route.X> -> <마디>` | link와 함께 | 레거시 |
| `data-component` | P L | 컴포넌트 이름 | 아무 곳 | 레거시 |
| `data-props` | P L | `<prop> <- <원천>` 목록 | component와 함께 | 보고서 P12 |
| `data-emit` | P | `<이벤트> -> <요청필드>` 목록 | action 안 component | 보고서 P12 |
| `data-uses` | P L | op 목록 | component | 보고서 P12 |
| `data-reason` | P L | 글 | component | 보고서 P12 |
| `data-outlet` | L | (값 없음) | `<slot>` | 레거시 |
| `data-nav` | L | 페이지 이름 또는 `/경로` | `<a>` | 레거시 |
| `data-logout` | L | (값 없음) 또는 op | 아무 곳 | 레거시 |
| `data-sitemap`, `data-entry`, `data-layout` | S | | `<nav>` | 레거시 |
| `data-page`, `data-index`, `data-menu`, `data-icon`, `data-crumb-field` | S | | `<li>` | 레거시 |
| `data-fetch`, `data-each`, `data-link`, `data-link-params`, `data-label-field` | S | | 동적 그룹 `<li>` | 레거시 |

**버린 것**

| 레거시 | 까닭 |
|---|---|
| `class` 금지(TM-10) + `<!-- @override class -->` | 사용자 결정: `class`는 style.css 컴포넌트 클래스만 허용. `@override`는 P09로 알림 |
| `data-variant`, `data-size` | 레거시 DESIGN.md 컴포넌트 변형이었다(예제 사용 0건). 시각은 style.css가 정하므로 `class="btn-primary"` 같은 컴포넌트 클래스로 대체. 쓰면 P05 |
| (만들지 않음) `data-tone` 등 의미 톤 | 톤(P3)은 라벨 사전이 열거 값 → (라벨, 톤)으로 갖고, 톤 → 겉모습은 style.css 컴포넌트 클래스가 정한다. STML에 톤 어휘를 두지 않는다 |
| 레거시 `data-param-*`의 원천 제약(`route.*`, `item.*`, 필드) | 버린 것이 아니라 넓혔다 |

보류: P14 다단계(`data-step`), P15 파생 값(어휘를 만들지 않음), 페이지 나눔(두 프로젝트 0건).

gozhip·nisabit 화면을 다시 쓰며(`testdata/proposals/`) 아직 표현하지 못한 결정(다음 어휘 후보):
입력 기본값(쿼리·carry로 미리 채우기, `<option selected>`), 입력값을 원천으로(조건부 필드, 연쇄 선택지, `<search>` 안 select의 op 선택지),
참조끼리 비교(`item.id = current_session_id`), 원래 가려던 곳으로 돌아가기·로그인 화면 안내 문구·작업 뒤 세션 끝내기, 레이아웃 fetch 공유,
같은 화면 상태 전환(다시 보내기, 시도 횟수)·op 잇기(가입 뒤 자동 로그인), 형식 `tel:`·층 라벨·키 묶어 쓰기, 라벨 사전의 hint 칸.

## 계약 전용 모드 (정할 것 4, 보고서 C1·C7·C8)

React를 계속 손으로 쓰는 화면(nisabit 같은)도 경계 검사를 받게 하는 모드다.

```html
<main data-route="/settings/security" data-access="auth" data-contract="SecuritySettings" data-feature="account">
  <section data-fetch="GetMySecurity"></section>
  <form data-action="ChangePassword">
    <input data-field="current_password"><input data-field="new_password">
    <output data-on-error="401:invalid_password"></output>
    <template data-outcome="*" data-redirect="security"></template>
  </form>
</main>
```

- **켜는 법**: 페이지 뿌리 `data-contract="<React 컴포넌트 이름>"`. 어휘는 일반 페이지와 같다(새 어휘 없음). 경로·접근·feature·op·파라미터·필드·결과·오류를 그대로 선언한다.
- **뜻**: 이 페이지의 화면은 만들지 않는다. 생성기는 경로·접근 가드·데이터 훅(op 호출, 파라미터, invalidate, capture)을 만들어 손 컴포넌트에 넘기고, 손 컴포넌트가 내용을 그린다.
- **단독 규칙**: 글자 금지(STV-026, 만들지 않으니 무시될 글), 아일랜드 권고 금지(STL-005), op 하나도 없으면 권고(STL-006). 나머지 규칙은 일반 페이지와 같다(경로, 원천, 짝 목록 …). STV-025(tsx 존재)은 면제(그 React는 specs 밖에 있다).
- **교차 규칙**(구현 안 함): C1 손 React가 실제로 부르는 op ⊆ 선언한 op(X-CONTRACT-01, TS import·호출 추적), C7·C8 요청 필수 필드·필수 파라미터가 선언됐는가(X-OA-07·08).

## 수준·경로

- **check**: 생성을 막는다. **lint**: 권고.
- **모든 단독 규칙은 Go(단순)다.** 면제(STV-025의 계약 페이지, STL-009의 레이아웃 뿌리·아일랜드 자리, STV-019의 라디오)와 연쇄(STV-013은 대상이 없으면 STV-029 몫으로 건너뜀, STV-030은 대상 있는 것만, STV-025와 STL-005는 겹치지 않게 나눔, STL-010·011·012는 manifest 몫이 남는 경우 말하지 않음)는 모두 if 한 단계로 끝난다. 도달 가능성(STL-012)도 뿌리 모으기·간선 모으기·너비 우선 탐색으로 나뉘어 면제가 서로 얽히지 않는다(메뉴에서 숨긴 가지는 `menuItems`가 아예 내려가지 않는다). 면제끼리 부딪치거나 우선순위가 겹치는 규칙이 없어 tangine 그래프를 쓰지 않았다. 그래프 후보는 교차 규칙의 X-TG·X-OA 오류 처리(아래)에 있다.

## 단독 규칙 (STV-*, STL-*)

규칙 표(`rules.go`)는 코드 상수와 탐지 함수만 갖는다. 수준은 코드 글자(V=check, L=lint)에서 나오고, 요약·옛 코드(ST-*, TM-*)·설명·예시·고치는 법은 `codes.yaml`에 있다(`yongl stml codes`, `yongl explain <CODE>`). `code_infos_test.go`가 예시를 실제로 파싱·검사해 bad는 그 코드를 내고 good은 진단이 없는지 본다.

### 레거시 규칙 처분

| 레거시 | 처분 |
|---|---|
| TM-09, 11, 26, 27, 28, 31, 32, 33, 36, 39, 40, 41, 42, 44, 48, 50(a), 54(ERROR) | 단독 규칙으로(위 표) |
| TM-52 | 버림. 생성 id가 이미 form 범위(`{op}-{field}`)이고 STML에 `id`가 없다. 두 action이 같은 본문 필드를 쓰는 것은 정당한 화면(로그인 MFA의 앱 코드·백업 코드 전환)이라 권고도 소음이었다(gozhip 1세대 16건) |
| TM-13 | 단독 일부 STL-010: 모든 페이지가 레이아웃을 스스로 정했을 때(뿌리 또는 사이트맵 블록 `data-layout`) 아무도 안 쓰는 레이아웃. 정하지 않은 페이지가 있으면 manifest `frontend.defaultLayout`이 그 레이아웃일 수 있어 X-MF-01 몫 |
| TM-43 | 단독 일부 STL-012: 사이트맵에 `data-index`가 있을 때 도달 가능성. 뿌리는 색인·`data-entry` 블록·`/` 경로·메뉴에 그려지는 페이지(숨긴 가지·세 단계 아래·필수 마디 제외)·동적 그룹 링크·레이아웃의 이동, 간선은 `data-link`·`data-nav`·`data-redirect`(페이지 이름 또는 경로가 맞는 페이지)·사이트맵 윗단계(빵부스러기). `data-index`가 없을 때 manifest `frontend.index`를 뿌리로 쓰는 부분은 X-MF-03 몫 |
| TM-49 | 옮기지 않음. 새 문법은 `sitemap.html`을 선택으로 했다(없으면 레이아웃 `data-nav`가 메뉴, GRAMMAR §11). "페이지가 있는데 사이트맵이 없다"는 오류가 아니다 |
| TM-51 | 단독 STL-011: 사이트맵 메뉴가 그리는 페이지가 있는데 레이아웃 파일이 없고 어느 페이지·블록도 레이아웃을 이름 대지 않음. 없는 레이아웃을 이름 대면 STV-034, manifest `frontend.defaultLayout`만 있는 경우는 X-MF-01 몫 |
| TM-10 | 뒤집음: class 허용(컴포넌트 클래스만, P07) + X-CS-01 |
| TM-17 | 결합자 허용(진행 저장소 문법). 구문 오류는 P07 |
| TM-25 | STV-002·03 |
| TM-30 | (a) STV-007, 스키마 부분은 교차 |
| TM-45 | 레거시에서 이미 은퇴 |
| TM-01~08, 12, 14~16, 18~24, 29, 34, 35, 37, 38, 46, 47, 53, 54(WARNING), 55~59 | 교차(아래). TM-13·43·51의 manifest 몫도 |

### 옛 코드 → 새 코드

진단 코드 규격은 `<SSOT 두 글자><P|V|L>-<세 자리>`(P 파싱·check, V 단독 검증·check, L 권고·lint; 글자와 수준이 늘 일치)다. 글자마다 001부터 옛 순서대로 매겼고, 은퇴한 ST-20(레거시 TM-52)은 번호를 받지 않았다. 옛 코드(ST-P01, ST-01 …)는 `codes.yaml`의 `legacy`에 있다.

## 교차 규칙 (구현하지 않음)

코드(안)는 `X-<상대 SSOT 접두사>-NN`이다(구현할 때 진단 코드 규격 `<두 글자><P|V|L>-<세 자리>`로 다시 매긴다). 접두사: STML `ST`, OpenAPI `OA-`, Features `FT-`, Manifest `MF-`, TANGDOWN `TG-`, Style(`style.css`) `CS-`, Hurl `HU-`, Models(sqlc 쿼리, `specs/models/<featureId>/*.sql`) `MO-`, DDL `PG-`. 라벨 사전·아일랜드·계약 React는 SSOT 접두사가 없어 이름을 쓴다.

경로 의견: G = Go(단순 대조), T = tangine 그래프 후보(면제·우선순위·연쇄 억제가 얽힘).

| 코드(안) | 대상 | 내용 | 레거시·보고서 | 경로 |
|---|---|---|---|---|
| X-OA-01 | OpenAPI | fetch·options·prefill·for·component uses·logout·contract op가 있고 GET(fetch)/비-GET(action, logout) | TM-01, 02, 03, 16, 37 | G |
| X-OA-02 | OpenAPI | data-param-* 이름이 op 파라미터, 필수 파라미터가 모두 채워짐 | TM-04, C8 | G |
| X-OA-03 | OpenAPI | data-field가 요청 본문 필드(fieldset 경로 포함), 필수 필드가 모두 입력됨(계약 페이지 포함) | TM-05, C7 | G |
| X-OA-04 | OpenAPI | bind·each·option-value/label·crumb-field·allowed·`<Op>.x`·capture·redirect-params 필드가 2xx 응답에, each는 배열 | TM-06, 07, 08, 14, 20, 30, 50, C4 | G |
| X-OA-05 | OpenAPI | 입력 위젯 ↔ 스키마 타입·enum(select/radio/checkbox, 날짜, 파일, map) | TM-19, C9 | G |
| X-OA-06 | OpenAPI | on-error 상태·코드가 op 응답에 선언됨, 선언된 4xx/5xx에 on-error 없음(lint) | TM-29, C12 | T(나머지 담당·treat-as·전역 문구표 면제가 얽힘) |
| X-OA-07 | OpenAPI | `query.*`·search param·sort 키가 op 쿼리 파라미터·정렬 enum | C2 | G |
| X-OA-08 | OpenAPI | outcome 조건 필드가 2xx 응답에, 분기가 응답 경우를 덮음 | C18 | G |
| X-OA-09 | OpenAPI | redirect 없는 변경 action(capture 면제) | TM-57 | T(capture·outcome·treat-as 면제) |
| X-OA-10 | OpenAPI | bind가 읽을 수 없는 타입(object/array, void 태그, img 비-URL) | TM-53 | G |
| X-OA-11 | OpenAPI | 편집 화면 prefill 누락, prefill이 필드를 다 못 채움, PATCH 전부 필수 | TM-54 WARN, 55, 56 | G |
| X-OA-12 | OpenAPI + manifest | 토큰: 보호 op를 부르는데 token capture 없음, capture가 안 쓰임, cookie 모드 capture, refresh·logout op | TM-21, 22, 24, 38, 58, 59 | T(모드별 면제가 많다) |
| X-OA-13 | OpenAPI | data-trigger="load" op가 멱등(GET 아님 허용하되 멱등 표시) | C17 | G |
| X-OA-14 | OpenAPI | data-reauth op가 재인증 scheme, pending 접근 페이지의 op가 pending 토큰 scheme | C13, C14 (정할 것 10) | G |
| X-MF-01 | manifest | defaultLayout·frontend.index가 있음, 레이아웃 안 쓰임(defaultLayout으로 쓰이는 경우, 단독 몫은 STL-010), index 없음·충돌, 사이트맵 레이아웃 호스트(defaultLayout만 있는 경우, 단독 몫은 STL-011) | TM-12, 13 일부, 34, 35, 42 일부, 51 일부 | G |
| X-MF-02 | features·manifest | data-roles가 features `roles:`(또는 예약어 `guest`·`signed`·`admin`)에, 역할 클레임 배선(role_field, claims capture) | TM-46, 47 | G |
| X-MF-03 | manifest + 사이트맵 | 도달 가능성에서 사이트맵 `data-index`가 없을 때 manifest `frontend.index`를 뿌리로 쓰는 부분(나머지 BFS는 단독 STL-012) | TM-43 일부 | G(STL-012의 뿌리에 index 하나를 더한다) |
| X-FT-01 | features | data-feature id가 features.yaml에, 페이지 op가 그 feature의 op, 프런트 있는 feature마다 화면이 있음 | P11, XMO-10~12 대체 (정할 것 9) | G |
| X-FT-02 | features | 상태 비교 값이 features `states`에, action 전이가 허용 전이 | TM-15, 18, 23 | G |
| X-TG-01 | TANGDOWN | data-allowed·`<Op>.can_x` 필드를 TANGDOWN이 계산해 응답에 싣는다(업무 판정이 화면에 복제되지 않음) | P5, C5 (정할 것 1) | T(판정 규칙의 예외 구조를 그대로 대조) |
| X-CS-01 | style.css | class 토큰이 `@layer components`에 선언된 클래스 | 사용자 결정 | G |
| X-LABEL-01 | 라벨·문구 사전 | `data-format="label"` 필드의 enum 값마다 라벨이 있음 | C10 (정할 것 2) | G |
| X-ISLAND-01 | components/*.tsx | 아일랜드가 실제 부르는 op ⊆ data-uses, props·emit 타입 | C15 | G |
| X-CONTRACT-01 | 손 React | 계약 페이지 컴포넌트가 실제 부르는 op ⊆ 선언 op | C1 | G |
| X-HU-01 | Hurl | 검색·정렬 쿼리 조합이 Hurl 필터 단언으로 검증됨 | C19 | G |

## 임시 결정 (보고서 "정할 것" 1~10)

사용자가 정하지 않은 항목은 보고서 권고를 임시 기본값으로 구현했다. 바꾸면 이 표와 해당 어휘·규칙만 고치면 된다.

| # | 물음 | 임시 결정 | 구현에 닿은 곳 |
|---|---|---|---|
| 1 | 업무 판정을 화면에 어떻게 | (a) 서버 응답 판정 필드. STML은 `data-allowed="<필드>"`(action), 조건식 `<Op>.can_x`로 가리킨다 | `data-allowed`, op 원천, X-TG-01 |
| 2 | 라벨·문구 사전 위치 | **미정.** `data-format="label"` 고리만 둔다. 사전 위치(features / `frontend/labels.yaml` / OpenAPI `x-labels`)와 다국어는 나중에 | `formats.go` `label`, X-LABEL-01 |
| 3 | 화면 ↔ feature 방향 | STML 쪽 페이지 뿌리 `data-feature="<id> …"`(여러 개 허용 — 대시보드). features.yaml은 승인·해시되는 사람 층이라 화면 목록 변경이 승인 잠금을 흔들지 않게 한다 | `data-feature`, X-FT-01 |
| 4 | 계약 전용 모드 | 둔다. 뿌리 `data-contract` | STV-026~37, "계약 전용 모드" |
| 5 | 오류를 무엇으로 가를까 | 상태 + 선택적 오류 `code`(`409:already_member`). "404/409면 성공처럼"은 화면 쪽 `data-treat-as="success"`로 임시 표현(API 계약으로 옮길지 미정) | `data-on-error`, `data-treat-as`, X-OA-06 |
| 6 | 필터 상태 위치 | URL 쿼리(`query.*`). 쿠키·localStorage 유지는 구현 | `query` 원천, `<search>`, `SortQuery = "sort"` |
| 7 | 형식·톤 집합 범위 | 한국 업무 형식(만원, 억, 한글 금액, 평, 주민번호 가림)을 기본 집합에. 톤은 라벨 사전 몫(2와 함께) | `formats.go` |
| 8 | 생성기가 고정한 문구·위젯 | 모델은 결정을 모두 담는다(위젯 = input type·select·fieldset, 생애주기 문구, 형식). 생성기가 따르도록 고친다(하위 호환보다 선언 우선) | "생성기 할 일" |
| 9 | 가짜 페이지·no-front | XMO-10을 feature 단위 커버리지로 바꾼다 | X-FT-01 |
| 10 | 토큰 용도 | STML 쪽만: `auth.pending` 싱크, `data-access="pending:<용도>"`, `data-reauth`. manifest·OpenAPI security scheme 구분은 백엔드 과제로 따로 | `capture_sinks.go`, `data-access`, X-OA-14 |

## 생성기 할 일 (범위 밖, 모델이 담은 결정을 따르게)

레거시 생성기가 이미 고친 결정(모두 모델로 표현된다):
- 경로 유도(`RoutePath`: 레거시 규칙 그대로, 복수형 포함), 사이트맵 메뉴·빵부스러기·동적 그룹, 레이아웃 outlet·logout, form-scoped id(`{op}-{field}`, TM-52), invalidates + redirect(onSuccess), prefill, capture(token·refresh·claims), redirect-params·link-params 대입, `:X?` 선택 마디 제거.

새로 따라야 할 것:
1. `<search data-for>` + `data-param` → URL 쿼리 상태, fetch 파라미터 `query.*`; `data-sort-key` 머리글 토글, `data-default-sort`; `data-link-query`.
2. 입력 위젯: `input type` 그대로, `select`(+`data-options`), 라디오·체크박스, `fieldset data-field` 중첩 객체·반복(`data-min/max`). 레거시처럼 늘 `<Input>`으로 만들지 않는다.
3. `data-format` 형식기(한국 형식 포함), `label` → 라벨 사전.
4. 조건식 전 문법(결합자, `me.*`, `env.*`, `<Op>.x`, 생애주기 forbidden·notfound), `data-allowed`로 버튼 숨김.
5. 결과 분기 `<template data-outcome>` + `data-carry`(다음 화면 `carry.*`), `data-on-success` 문구.
6. 상태별 오류 `data-on-error="409:code"`, `data-error-field`(입력 옆), `data-treat-as`.
7. 확인 `data-confirm`(문구, dialog, type-match), `data-reauth`, `data-access`(guest·auth·pending 가드), `data-roles`.
8. `data-trigger="load"` 진입 시 실행, `data-strip-query`.
9. 아일랜드 `data-props`·`data-emit`·`data-uses` 배선. 계약 전용 페이지: 화면 대신 경로·가드·데이터 훅 + 손 컴포넌트 연결.
10. `class` → style.css 컴포넌트 클래스 그대로 출력(유틸리티 생성 금지). 생애주기 문구·Yes/No 같은 고정 문구는 라벨·문구 사전으로.
11. 페이지네이션(레거시: OpenAPI x-pagination 유도)은 유지.
