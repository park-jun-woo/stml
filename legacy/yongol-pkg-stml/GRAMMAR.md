# STML 문법

STML은 화면 SSOT다. HTML5 의미 요소와 `data-*` 속성으로 화면 구조·경로·접근·화면 ↔ op 바인딩·폼·행동·결과·오류 처리를 선언한다.
이 문서는 STML을 처음부터 바르게 쓰는 법이다. 진단 코드 목록은 `yongl stml codes`, 코드 하나의 설명은 `yongl explain <CODE>`가 보여 준다.
검사: `yongl stml check <frontend 폴더 또는 .html 파일>`(파일을 주면 그 파일이 속한 프런트 폴더 전체를 읽고 그 파일의 진단만 보인다).

세 원칙:

- **구현을 쓰지 않는다.** `style`·`id`·이벤트 처리기·`<script>`는 없다. 겉모습은 `style.css`가 정하고 STML은 `class`로 거기 선언된 컴포넌트 클래스 이름만 가리킨다.
- **업무 판정은 서버가 한다.** "이 버튼을 보여도 되나"는 응답 필드(`data-allowed="can_delete"`, 조건 `can_edit`)로 받는다. 화면이 계산하지 않는다.
- **조용히 버리지 않는다.** 모르는 요소·속성·값, 놓일 수 없는 자리는 모두 `file:line:col` 진단이다.

## 1. 파일 위치

| 경로 | 종류 | 이름 |
|---|---|---|
| `<specs>/frontend/*.html` | 페이지(화면 하나) | 파일 이름(확장자 뺀) = 페이지 이름 |
| `<specs>/frontend/layouts/*.html` | 레이아웃(화면 틀) | 파일 이름 = 레이아웃 이름 |
| `<specs>/frontend/sitemap.html` | 사이트맵(메뉴·빵부스러기·첫 화면) | 고정 |
| `<specs>/frontend/components/*.tsx` | 아일랜드 컴포넌트(손 React) | 파일 이름 = 컴포넌트 이름. 내용은 읽지 않는다 |

- 페이지·레이아웃 파일 이름은 `^[a-z0-9][a-z0-9_-]*$`(소문자, `-`·`_`)다. `PostDetail.html`은 STP-009.
- 다중 도메인 프로젝트는 `<specs>/frontend/<domain>/`마다 위 구조를 따로 갖고, 검사도 도메인 폴더마다 한다.
- 프런트 폴더의 다른 하위 폴더(`frontend/old/x.html`, `layouts/sub/x.html`)에 있는 `.html`은 읽지 않고 STP-010으로 알린다.
- `sitemap.html`은 없어도 된다. 없으면 레이아웃의 `data-nav`가 메뉴다.

## 2. 파일 공통 문법

- HTML 조각이다. `<!DOCTYPE>`·`<html>`·`<head>`·`<body>`를 쓰지 않는다.
- **닫는 태그를 꼭 쓴다.** 브라우저처럼 `<p>`·`<li>`를 저절로 닫지 않는다. 닫는 태그가 없는 것은 void 요소 `input img br hr` 넷뿐이다. 빈 요소는 `<slot data-outlet></slot>` 또는 `<slot data-outlet/>`.
- 페이지·레이아웃 파일은 **뿌리 요소가 정확히 하나**다. 글자는 모두 뿌리 안에 둔다(STP-009).
- 속성 이름은 소문자로 읽고 값의 엔티티(`&amp;`)는 풀어 읽는다. 한 요소에 같은 속성 두 번은 STP-008.
- 값 없는 속성(`data-outlet`, `data-reauth`, `data-index` …)은 이름만 쓴다(`=""`도 같다). 값을 주면 STP-007.
- 주석은 읽지 않는다. 옛 `<!-- @override class=… -->`는 STL-001(lint).

## 3. 요소

허용 요소(이 밖은 STP-003):

```
main section article aside header footer nav
h1 h2 h3 h4 h5 h6 p blockquote address
ul ol li dl dt dd
table caption thead tbody tfoot tr th td
form fieldset legend label input select option textarea button output search dialog details summary
a span strong em small time abbr mark code pre
figure figcaption img br hr
template slot div
```

- `<div>`는 읽지만 STL-009가 의미 있는 요소를 권한다. 레이아웃 뿌리와 `data-component`·`data-action`·`data-fetch`가 붙은 `div`는 면제.
- `<template>`은 `data-outcome`, `<slot>`은 `data-outlet`, `<search>`는 `data-for`와만 뜻이 있다(없으면 STV-009).
- `<b>`·`<i>` 대신 `<strong>`·`<em>`.

## 4. HTML 속성

| 요소 | 받는 속성 |
|---|---|
| 모든 요소 | `title`, `class` |
| `a` | `href`(사이트맵의 외부 링크) |
| `img` | `alt`, `src` |
| `input` | `type`, `placeholder`, `accept`, `value`, `autocomplete`, `readonly`, `multiple` |
| `textarea` | `placeholder`, `readonly` |
| `select` | `multiple` |
| `option` | `value` |
| `button` | `type`(`submit` 또는 `button`) |

- 그 밖(`style`, `id`, `for`, `aria-*`, `on*`, `required`, `min`, `max`, `minlength`, `maxlength`, `pattern`, `step`, `disabled` …)은 STP-004다. 입력 제약은 OpenAPI 요청 스키마가 정한다. `<label>`은 `for` 대신 입력을 감싼다.
- `<input type>`: `text email password number tel url search date datetime-local time month checkbox radio file hidden`. 위젯 결정이다(생성기가 그대로 따른다).
- `class`: 공백으로 나눈 토큰마다 style.css `@layer components`의 컴포넌트 클래스 이름(소문자 kebab, `btn-primary`)이다. Tailwind 유틸리티(`flex`, `hidden`, `p-4`, `bg-primary`, `text-sm`, `grid-cols-2` 등 유틸리티 이름공간으로 시작하는 것), 변형(`hover:x`, `md:x`), 임의 값(`p-[13px]`)은 STP-007.

## 5. 값 문법

### 이름

| 꼴 | 규칙 | 예 |
|---|---|---|
| op | operationId, PascalCase `^[A-Z][A-Za-z0-9]*$` | `ListPosts` |
| 컴포넌트 | 같은 꼴 | `ActivityChart` |
| 페이지·레이아웃 이름 | `^[a-z0-9][a-z0-9_-]*$` | `post-detail` |
| 필드 | 식별자 `^[A-Za-z_][A-Za-z0-9_]*$` | `title` |
| 필드 경로 | 식별자를 `.`로 이음 | `author.name` |
| 쿼리 이름 | `^[A-Za-z_][A-Za-z0-9_.-]*$` | `status`, `sort` |
| feature id | `^[a-z][a-z0-9_]*$`(features.yaml) | `post_board` |
| 역할 | `^[A-Za-z_][A-Za-z0-9_.-]*$` | `admin` |
| 경로 패턴 | `/` 또는 `/`로 시작하는 마디: 소문자 글자 또는 `:Name`(필수)·`:Name?`(선택) | `/posts/:PostID/:Tab?` |
| 대상 | 페이지 이름 또는 `/`로 시작하는 경로 | `post-list`, `/posts` |

### 값 원천

속성이 값을 어디서 가져오는지 쓰는 꼴이다. 첫 낱말로 갈린다.

| 꼴 | 종류 | 뜻 |
|---|---|---|
| `route.<Name>` | route | 이 페이지 경로 마디(대소문자 그대로) |
| `item.<field>` | item | 둘러싼 `data-each`의 행 |
| `query.<name>` | query | URL 쿼리 |
| `carry.<name>` | carry | 앞 화면이 `data-carry`로 넘긴 값 |
| `me.<claim>` | me | 로그인 사용자 클레임 |
| `env.<flag>` | env | 프런트 빌드 플래그 |
| `<Op>.<field>` | op | 같은 페이지 `data-fetch`의 응답(대문자로 시작하면 op) |
| `<field>` | field | 둘러싼 응답(또는 action 응답)의 필드 |
| `'text'`, `42` | literal | 고정값(정수, 작은따옴표 글) |

속성마다 받는 종류:

| 속성 | 받는 원천 |
|---|---|
| `data-param-<arg>` | route, item, query, carry, me, literal |
| `data-link-params` | item, route |
| `data-redirect-params` | field, route, query |
| `data-link-query` | item, route, query, literal |
| `data-props` | field, item, route, query, carry, me, literal |
| `data-match` | me, field, item, route, carry |

### 짝 목록

쉼표로 나눈 항목. 화살표 방향은 속성마다 정해져 있다.

| 속성 | 항목 꼴 |
|---|---|
| `data-link-params`, `data-redirect-params` | `<원천> -> <경로 마디>`. 대상 경로의 필수 마디가 정확히 하나면 `<원천>`만 써도 된다 |
| `data-link-query` | `<원천> -> <쿼리 이름>` |
| `data-props` | `<prop> <- <원천>` |
| `data-emit` | `<이벤트> -> <요청 필드 경로>` |
| `data-capture` | `<응답 필드> -> auth.token` / `auth.refresh` / `auth.pending` / `auth.claims.<name>` |

### 목록

- 공백으로 나눔: `data-invalidates`, `data-uses`, `data-feature`, `data-carry`, `data-strip-query`.
- 쉼표로 나눔: `data-roles`(`"editor, admin"`).

### 조건식 (`data-state`, `data-enabled-when`, `data-outcome`)

```
guard     := term (("&&" | "||") term)*
term      := "!"? atom
atom      := "(" guard ")" | ref (op value | "." lifecycle)?
ref       := ident ("." ident)*          원천 규칙대로 분류(item.x, me.x, <Op>.x, 필드 …)
op        := = != < <= > >=
value     := 낱말(enum 값) | 수 | 'text' | "text"
lifecycle := loading | error | empty | forbidden | notfound
```

- 같음은 `=` 하나(`status = draft`). `==`, `&`, `|`, 함수 호출, 산술은 STP-007.
- 맨 참조는 참·거짓으로 읽는다(`can_edit`, `!locked`).
- 생애주기: `ListPosts.loading`(op), `posts.empty`(배열 필드).
- `<Op>.x`의 op는 같은 페이지 `data-fetch`여야 한다(STV-011).

### 그 밖의 값

| 속성 | 값 |
|---|---|
| `data-access` | `guest`(로그인 전용), `public`(누구나), `auth`(로그인), `pending:<용도>`(`pending:mfa`) |
| `data-format` | `money money.manwon money.eok money.hangul date datetime relative phone area.pyeong percent bytes mask.rrn label` |
| `data-default-sort` | `<쿼리 값> asc` 또는 `<쿼리 값> desc` |
| `data-on-error` | 값 없음 = 나머지 모두, 또는 공백으로 나눈 `<상태>[:<오류 코드>]`(`409`, `409:email_taken`, 상태 400~599) |
| `data-min`, `data-max` | 0 이상 정수 |
| `data-trigger` | `load` |
| `data-treat-as` | `success` |
| `data-confirm` | action 위: 확인 문구. `<dialog>` 위: `""` 또는 `type-match` |
| `data-logout` | 값 없음(클라이언트만) 또는 세션을 끝내는 op |
| `data-reason` | 글(비우면 STP-007) |
| `data-menu` | `true`(기본) 또는 `false` |
| `data-icon` | kebab 이름 |

## 6. 페이지 어휘

`P` = 페이지, `L` = 레이아웃에서도 읽음. 놓인 자리가 틀리면 STV-001~009(자리 규칙)이다.

**뿌리 요소에만** (STV-001):

| 속성 | 값 |
|---|---|
| `data-route` | 경로 패턴. 없으면 파일 이름에서 유도(§9) |
| `data-layout` | 레이아웃 이름 |
| `data-access`, `data-roles` | 접근, 역할 목록(역할은 `auth`와만, STV-024) |
| `data-feature` | features.yaml feature id 목록 |
| `data-contract` | 계약 전용 모드(§8) |

**데이터 표시**:

| 속성 | 자리 | 값 |
|---|---|---|
| `data-fetch` | 아무 요소(action 안 금지) | GET op. 안쪽이 그 응답을 읽는다 |
| `data-param-<arg>` | fetch·action·options·component 요소 | 원천. op 인자 이름은 `<arg>`(kebab은 camelCase로) |
| `data-each` | fetch 안 또는 fetch 요소 자신 | 배열 필드 경로. 안쪽은 행을 읽는다(`item.*`) |
| `data-bind` | fetch 안 표시 요소(input·select·textarea·br·hr 아님) | 필드 경로 |
| `data-format` | `data-bind`와 함께 | 형식 |
| `data-state` | 아무 요소 | 조건식. 참일 때만 보인다 |
| `data-allowed` | action 요소 | 응답 필드(서버 판정). 거짓이면 숨는다 |

**검색·정렬** (목록 상태는 URL 쿼리다):

| 속성 | 자리 | 값 |
|---|---|---|
| `data-for` | `<search>` | 이 페이지 fetch op. 그 fetch는 안의 컨트롤마다 `query.<name>`을 읽어야 한다(STV-012) |
| `data-param` | `<search>` 안 `input`·`select` | 쿼리 이름 |
| `data-sort-key` | fetch 안 `<th>` | 정렬 쿼리 값. fetch가 `query.sort`를 읽어야 한다(STV-014) |
| `data-default-sort` | fetch 요소 | `<key> asc\|desc` |
| `data-link-query` | `data-link`와 함께 | 대상 페이지가 읽는 쿼리로 넘김(STV-013) |

**변경(action)**: `data-action`이 붙은 요소(보통 `<form>`, 버튼 하나면 `<button>`)가 요청 하나다. action 안에 action·fetch를 두지 않는다(STV-005).

| 속성 | 자리 | 값 |
|---|---|---|
| `data-action` | 아무 요소 | 비-GET op |
| `data-field` | action 안 `input`·`select`·`textarea`·`fieldset`·아일랜드 | 요청 필드. `fieldset data-field`는 중첩 객체이고 안쪽 필드는 그 아래 경로다 |
| `data-min`, `data-max` | `fieldset data-field` | 반복 개수 |
| `data-options`, `data-option-value`, `data-option-label` | `<select data-field>` | 선택지 op, 값·라벨 필드 |
| `data-enabled-when` | action 요소 또는 `data-field` 입력 | 조건식 |
| `data-invalidates` | action 요소 | 성공 뒤 다시 읽을 op 목록 |
| `data-redirect` | action 요소 또는 `<template data-outcome>` | 대상 |
| `data-redirect-params` | `data-redirect`와 함께(페이지 이름일 때만) | 짝 목록 |
| `data-capture` | action 요소 | 응답 → 인증 저장소 |
| `data-prefill` | action 요소 | 폼을 채울 같은 페이지 fetch op(STV-010) |
| `data-confirm`, `data-reauth` | action 요소(확인은 `<dialog>`도) | 확인 문구, 재인증(값 없음) |
| `data-match`, `data-confirm-input` | `<dialog data-confirm="type-match">`, 그 안 `<input>` | 똑같이 입력할 값, 입력칸(정확히 하나) |
| `data-trigger` | action 요소 | `load`: 진입 시 실행(사용자 입력 금지, STV-021) |
| `data-strip-query` | action 요소 | 실행 뒤 URL에서 지울 쿼리 |
| `data-on-error` | action 안 | 오류 문구. 한 action에 같은 경우 두 번 금지(STV-016) |
| `data-error-field` | `data-on-error`와 함께 | 문구를 붙일 같은 action의 `data-field`(STV-015) |
| `data-treat-as` | `data-on-error`와 함께 | `success` |
| `data-on-success` | action 안 | 성공 문구(값 없음). 안의 `data-bind`는 action 응답을 읽는다 |
| `data-outcome` | action 안 `<template>` | `*` 또는 응답 조건. `*` 정확히 하나, 분기마다 `data-redirect`, action 자신의 `data-redirect` 금지(STV-017) |
| `data-carry` | action 또는 outcome(페이지 이름 redirect와 함께) | 다음 화면에 `carry.*`로 넘길 응답 필드 |

`data-field`·`data-on-error`·`data-on-success`·`data-outcome`·`data-confirm-input`·`data-emit`은 action 밖에 두면 STV-003이다.
라디오와 값 있는 체크박스만 한 `data-field`를 나눠 쓴다(STV-019). 라디오에는 `value`가 있어야 한다(STV-023).

**이동** (P·L):

| 속성 | 자리 | 값 |
|---|---|---|
| `data-link` | 아무 요소(같은 요소에 `data-action` 금지) | 페이지 이름 |
| `data-link-params` | `data-link`와 함께 | 대상 경로의 필수 마디를 모두 채운다(STV-030) |

**아일랜드** (P·L, `data-emit`은 P): STML로 못 그리는 부분만 손 React로 격리한다.

| 속성 | 값 |
|---|---|
| `data-component` | 컴포넌트 이름. `components/<Name>.tsx`가 있어야 한다(STV-025) |
| `data-props` | `<prop> <- <원천>` 목록 |
| `data-emit` | action 안에서 `<이벤트> -> <요청 필드>` 목록 |
| `data-uses` | 컴포넌트가 직접 부르는 op 목록(쓰는 곳마다 같게, STL-004) |
| `data-reason` | 왜 STML로 못 쓰는지(없으면 STL-003) |

## 7. 레이아웃과 사이트맵

**레이아웃** (`layouts/<name>.html`): 뿌리 하나, 그 안에 `<slot data-outlet></slot>` 정확히 하나(STV-032). 레이아웃만 읽는 어휘:

| 속성 | 자리 | 값 |
|---|---|---|
| `data-outlet` | `<slot>` | 값 없음. 페이지가 그려지는 곳 |
| `data-nav` | `<a>` | 메뉴 항목 대상. `sitemap.html`이 있으면 쓰지 않는다(STV-035). 필수 마디 있는 페이지 금지(STV-036) |
| `data-logout` | 아무 요소 | 레이아웃마다 하나(STV-033) |

레이아웃에서는 `data-link`·`data-link-params`·아일랜드 어휘도 읽지만 `route.*`는 쓸 수 없다(모든 페이지에 그려진다). 그 밖의 페이지 어휘는 STP-006.

**사이트맵** (`sitemap.html`): 맨 위는 `<nav data-sitemap>` 블록뿐, 그 안은 `<ul>`, `<ul>` 안은 `<li>`뿐이다(STP-009).

| 자리 | 속성 |
|---|---|
| `<nav data-sitemap>` | `data-layout`(블록 페이지의 레이아웃), `data-entry`(로그인 전 진입 블록, 값 없음), `data-access` |
| `<li>` | `data-page`, `data-index`(첫 화면, 하나), `data-menu="false"`(메뉴에서 숨김), `data-icon`, `data-roles`, `data-crumb-field`(빵부스러기 라벨 필드, 그 페이지에 fetch 필요), `data-access` |
| 동적 그룹 `<ul>` | `data-fetch`, `data-each`, `data-link`, `data-link-params`, `data-label-field`(넷 이상 함께, `data-entry` 블록 밖, STV-041) |

- `<li>`의 글자가 라벨이다. `<li>`는 라벨, `<a href>` 하나(외부 링크), 하위 `<ul>` 하나만 담는다.
- 항목은 페이지(`data-page`) 또는 외부 링크(`<a href>`) 또는 그룹(라벨 + 하위 `<ul>`)이다. 페이지 전용 속성(`data-index`·`data-menu`·`data-crumb-field`)을 다른 항목에 두면 STV-038.
- 메뉴와 빵부스러기는 레이아웃에 그려진다. 메뉴가 그리는 페이지가 있는데 레이아웃 파일이 없고 아무도 레이아웃을 이름 대지 않으면 STL-011.
- 모든 페이지가 레이아웃을 스스로 정했는데(뿌리 또는 블록 `data-layout`) 아무도 쓰지 않는 레이아웃은 STL-010.
- `data-index`가 있으면 모든 페이지가 뿌리(색인, `data-entry` 블록, `/` 경로, 메뉴에 그려지는 페이지, 동적 그룹 링크, 레이아웃의 이동)에서 `data-link`·`data-nav`·`data-redirect`·빵부스러기(사이트맵 윗단계)를 따라 닿아야 한다(STL-012). 메일 링크처럼 밖에서 들어오는 페이지는 `data-entry` 블록에 `data-menu="false"`로 싣는다.
- 페이지는 한 번만 싣는다(STV-039). 접근은 항목 → 가장 가까운 조상 항목 → 블록 순으로 물려받는다. 페이지 뿌리에 다른 `data-access`를 쓰면 STV-042.

## 8. 계약 전용 모드

화면을 손 React로 계속 쓰면서 경계만 선언하는 페이지다. 뿌리에 `data-contract="<React 컴포넌트 이름>"`을 붙인다. 어휘는 일반 페이지와 같다.
생성기는 경로·접근 가드·데이터 훅(op 호출, 파라미터, invalidate, capture)만 만들어 그 컴포넌트에 넘긴다.

- 글자를 쓰지 않는다(STV-026). 요소는 비워 둔다.
- 아일랜드를 두지 않는다(STL-005). `components/*.tsx`가 없어도 된다(그 React는 specs 밖).
- op를 하나 이상 선언한다(STL-006).

## 9. 경로

- `data-route`가 있으면 그것이 경로다.
- 없으면 `/<페이지 이름>`, 이름이 `-detail`로 끝나면 앞부분 복수형(`post-detail` → `/posts`), 그 뒤에 페이지가 읽는 `route.<Name>`마다 마디를 붙인다: fetch·options가 읽으면 필수 `:Name`, action만 읽으면 선택 `:Name?`.
- 두 페이지가 같은 경로(마디 이름 무시)면 STV-027. 페이지가 읽는 `route.X`는 경로 마디여야 하고(STV-028), 선언한 마디는 읽혀야 한다(STL-007).
- 헷갈리지 않게 마디가 있는 페이지는 `data-route`를 쓴다.

## 10. 전체 예 (단일 사이트)

아래 파일들이 함께 프런트 폴더 하나다(시험이 이 블록들을 경로대로 써서 검사한다).

레이아웃:

```html ok frontend/layouts/main.html
<div class="app-shell">
  <header>
    <a data-link="index">홈</a>
    <button type="button" data-logout="Logout">로그아웃</button>
  </header>
  <slot data-outlet></slot>
</div>
```

사이트맵:

```html ok frontend/sitemap.html
<nav data-sitemap data-layout="main" data-access="auth">
  <ul>
    <li data-page="index" data-index data-icon="home">홈</li>
    <li>게시판
      <ul>
        <li data-page="post-list" data-icon="list">글 목록</li>
        <li data-page="post-detail" data-menu="false" data-crumb-field="title"></li>
        <li data-page="post-edit" data-menu="false"></li>
      </ul>
    </li>
    <li data-page="settings" data-icon="lock">보안 설정</li>
    <li>내 게시판
      <ul data-fetch="ListMyBoards" data-each="boards" data-link="board" data-link-params="item.id -> BoardID" data-label-field="name"></ul>
    </li>
    <li><a href="https://help.example.com">도움말</a></li>
  </ul>
</nav>
<nav data-sitemap data-entry data-access="guest">
  <ul>
    <li data-page="login">로그인</li>
    <li data-page="verify-email" data-menu="false" data-access="public"></li>
  </ul>
</nav>
```

첫 화면: fetch, 형식, 조건식, 쿼리를 넘기는 링크.

```html ok frontend/index.html
<main data-route="/" data-layout="main" data-feature="dashboard">
  <h1>대시보드</h1>
  <section data-fetch="GetDashboard">
    <p data-state="GetDashboard.loading">불러오는 중</p>
    <p data-state="GetDashboard.error">불러오지 못했습니다</p>
    <dl>
      <dt>이번 달 매출</dt><dd data-bind="monthly_sales" data-format="money.manwon"></dd>
      <dt>갱신</dt><dd><time data-bind="updated_at" data-format="relative"></time></dd>
    </dl>
    <p data-state="pending_count > 0 && (me.role = 'admin' || me.role = 'editor')">
      검토할 글 <strong data-bind="pending_count"></strong>건
    </p>
    <p data-state="env.beta">베타 기능이 켜져 있습니다</p>
  </section>
  <a data-link="post-list" data-link-query="'draft' -> status" class="btn-secondary">임시 저장 글</a>
</main>
```

목록: 검색, 정렬, 반복, 행 링크.

```html ok frontend/post-list.html
<main data-route="/posts" data-layout="main">
  <h1>글 목록</h1>
  <a data-link="post-new" class="btn-primary">새 글</a>
  <search data-for="ListPosts">
    <label>검색 <input type="search" data-param="q" placeholder="제목"></label>
    <label>상태
      <select data-param="status">
        <option value="">전체</option>
        <option value="draft">임시</option>
        <option value="published">게시</option>
      </select>
    </label>
  </search>
  <section data-fetch="ListPosts" data-param-q="query.q" data-param-status="query.status" data-param-sort="query.sort" data-default-sort="created_at desc">
    <p data-state="posts.empty">글이 없습니다</p>
    <table>
      <thead><tr><th data-sort-key="title">제목</th><th data-sort-key="created_at">작성일</th><th>상태</th></tr></thead>
      <tbody data-each="posts">
        <tr>
          <td><a data-link="post-detail" data-link-params="item.id -> PostID"><span data-bind="title"></span></a></td>
          <td data-bind="created_at" data-format="date"></td>
          <td data-bind="status" data-format="label"></td>
        </tr>
      </tbody>
    </table>
  </section>
</main>
```

상세: 경로 마디, 서버 판정, 확인 dialog, 상태별 오류.

```html ok frontend/post-detail.html
<main data-route="/posts/:PostID" data-layout="main">
  <article data-fetch="GetPost" data-param-id="route.PostID">
    <p data-state="GetPost.notfound">없는 글입니다</p>
    <h1 data-bind="title"></h1>
    <p data-bind="body"></p>
    <ul data-each="tags"><li data-bind="name"></li></ul>
    <a data-link="post-edit" data-link-params="route.PostID -> PostID" data-state="can_edit">고치기</a>
    <a data-link="post-draft" data-link-params="route.PostID -> PostID" data-state="status = draft">임시 저장본</a>
    <button type="button" data-action="PublishPost" data-param-id="route.PostID" data-state="status = draft" data-confirm="게시할까요?" data-invalidates="GetPost">게시</button>
    <form data-action="DeletePost" data-param-id="route.PostID" data-allowed="can_delete" data-reauth data-invalidates="ListPosts" data-redirect="post-list">
      <dialog data-confirm="type-match" data-match="title">
        <p>지우려면 제목을 똑같이 입력하세요.</p>
        <input data-confirm-input>
      </dialog>
      <p data-on-error="403">지울 권한이 없습니다</p>
      <p data-on-error="404" data-treat-as="success"></p>
      <p data-on-error>지우지 못했습니다</p>
      <button type="submit">지우기</button>
    </form>
  </article>
</main>
```

새 글: 결과 분기와 carry.

```html ok frontend/post-new.html
<main data-route="/posts/new" data-layout="main">
  <h1>새 글</h1>
  <form data-action="CreatePost" data-invalidates="ListPosts">
    <label>제목 <input data-field="title"></label>
    <label>본문 <textarea data-field="body"></textarea></label>
    <template data-outcome="needs_review" data-redirect="post-review" data-carry="review_id"></template>
    <template data-outcome="*" data-redirect="post-detail" data-redirect-params="id -> PostID"></template>
    <p data-on-error="400">입력을 확인하세요</p>
    <button type="submit">올리기</button>
  </form>
</main>
```

```html ok frontend/post-review.html
<main data-layout="main">
  <section data-fetch="GetReview" data-param-id="carry.review_id">
    <h1>검토 대기</h1>
    <p data-bind="message"></p>
  </section>
</main>
```

고치기: prefill, 선택지, 중첩·반복 필드, 라디오, 역할.

```html ok frontend/post-edit.html
<main data-route="/posts/:PostID/edit" data-layout="main" data-access="auth" data-roles="editor, admin">
  <section data-fetch="GetPost" data-param-id="route.PostID">
    <form data-action="UpdatePost" data-param-id="route.PostID" data-prefill="GetPost" data-invalidates="GetPost ListPosts" data-redirect="post-detail" data-redirect-params="route.PostID -> PostID">
      <label>제목 <input data-field="title"></label>
      <label>본문 <textarea data-field="body" data-enabled-when="!locked"></textarea></label>
      <label>분류 <select data-field="category_id" data-options="ListCategories" data-option-value="id" data-option-label="name"></select></label>
      <fieldset data-field="attachments" data-min="0" data-max="5">
        <legend>첨부</legend>
        <input type="url" data-field="url">
      </fieldset>
      <fieldset>
        <legend>공개 범위</legend>
        <label><input type="radio" data-field="visibility" value="public"> 전체</label>
        <label><input type="radio" data-field="visibility" value="members"> 회원</label>
      </fieldset>
      <label><input type="checkbox" data-field="pinned"> 맨 위 고정</label>
      <p data-on-error="409:title_taken" data-error-field="title">같은 제목이 있습니다</p>
      <output data-on-success>저장했습니다</output>
      <button type="submit">저장</button>
    </form>
  </section>
</main>
```

로그인과 진입 시 실행:

```html ok frontend/login.html
<main data-access="guest">
  <h1>로그인</h1>
  <form data-action="Login" data-capture="access_token -> auth.token, refresh_token -> auth.refresh" data-redirect="index">
    <label>이메일 <input type="email" data-field="email" autocomplete="email"></label>
    <label>비밀번호 <input type="password" data-field="password" autocomplete="current-password"></label>
    <p data-on-error="401">이메일 또는 비밀번호가 맞지 않습니다</p>
    <button type="submit">로그인</button>
  </form>
</main>
```

```html ok frontend/verify-email.html
<main data-route="/verify-email" data-access="public">
  <form data-action="VerifyEmail" data-param-token="query.token" data-trigger="load" data-strip-query="token" data-redirect="login">
    <p data-on-error="410">링크가 만료되었습니다</p>
  </form>
</main>
```

아일랜드(사이트맵 동적 그룹이 여는 페이지):

```html ok frontend/board.html
<main data-route="/boards/:BoardID" data-layout="main">
  <section data-fetch="GetBoard" data-param-id="route.BoardID">
    <h1 data-bind="name"></h1>
    <figure data-component="ActivityChart" data-props="series <- weekly, title <- '주간 활동'" data-uses="GetBoardStats" data-reason="차트 라이브러리(recharts)"></figure>
  </section>
  <form data-action="AttachFile" data-param-board-id="route.BoardID">
    <section data-component="FileDrop" data-emit="uploaded -> file_id" data-reason="끌어 놓기 업로드"></section>
    <button type="submit">첨부</button>
  </form>
</main>
```

```tsx ok frontend/components/ActivityChart.tsx
export default function ActivityChart() { return null }
```

```tsx ok frontend/components/FileDrop.tsx
export default function FileDrop() { return null }
```

계약 전용 페이지:

```html ok frontend/settings.html
<main data-route="/settings/security" data-access="auth" data-contract="SecuritySettings" data-feature="account">
  <section data-fetch="GetMySecurity"></section>
  <form data-action="ChangePassword">
    <input type="password" data-field="current_password">
    <input type="password" data-field="new_password">
    <output data-on-error="401:invalid_password"></output>
    <template data-outcome="*" data-redirect="settings"></template>
  </form>
</main>
```

## 11. 예: 다중 도메인, 사이트맵 없는 레이아웃 메뉴

도메인 `admin`의 프런트 폴더 `frontend/admin/`(별도 사이트로 검사한다). `sitemap.html`이 없으니 메뉴는 레이아웃의 `data-nav`다.

```html ok frontend/admin/layouts/admin.html
<div class="admin-shell">
  <nav>
    <a data-nav="users">사용자</a>
    <a data-nav="/audit">감사 기록</a>
  </nav>
  <slot data-outlet></slot>
</div>
```

```html ok frontend/admin/users.html
<main data-layout="admin" data-access="auth" data-roles="admin">
  <section data-fetch="ListUsers">
    <ul data-each="users"><li data-bind="email"></li></ul>
  </section>
</main>
```

```html ok frontend/admin/audit.html
<main data-route="/audit" data-layout="admin" data-access="auth" data-roles="admin">
  <section data-fetch="ListAuditLogs">
    <ol data-each="logs"><li><time data-bind="at" data-format="datetime"></time> <span data-bind="action"></span></li></ol>
  </section>
</main>
```

## 12. 자주 틀리는 것

| 틀림 | 바름 | 코드 |
|---|---|---|
| `<p>`·`<li>`를 닫지 않음 | 닫는 태그를 쓴다 | STP-002 |
| `<div class="flex gap-4 p-4">` | `<section class="toolbar">`(style.css 컴포넌트 클래스) | STP-007, STL-009 |
| `<input required maxlength="20">` | OpenAPI 요청 스키마에 선언 | STP-004 |
| `<label for="email">` + `<input id="email">` | `<label>이메일 <input data-field="email"></label>` | STP-004 |
| `<button onclick="…">` | `data-action`, `data-link`, 아일랜드 | STP-004 |
| `data-state="status == 'draft'"` | `data-state="status = draft"` | STP-007 |
| `data-route="posts/:id"` | `data-route="/posts/:PostID"`(앞 `/`, 읽는 `route.PostID`와 같은 대소문자) | STP-007, STV-028 |
| `data-fetch="listPosts"` | `data-fetch="ListPosts"`(operationId) | STP-007 |
| `data-link="post-detail.html"`, `data-link="/posts/1"` | `data-link="post-detail" data-link-params="item.id -> PostID"` | STP-007, STV-030 |
| `data-redirect-params="item.id -> PostID"` | redirect는 응답 필드·`route.*`·`query.*`: `"id -> PostID"` | STP-007 |
| `data-link-params="route.X"` 레이아웃·사이트맵에서 | 레이아웃·사이트맵에는 현재 경로가 없다 | STV-030 |
| `data-roles="admin editor"` | 쉼표: `data-roles="admin, editor"` | STP-007 |
| `data-invalidates="A, B"` | 공백: `data-invalidates="A B"` | STP-007 |
| `<form data-action="X" data-redirect="a">` + `<template data-outcome>` | redirect는 `<template data-outcome="*">` 안으로 | STV-017 |
| `data-on-error="409"` 두 번 | `409:code_a`, `409:code_b`로 가른다 | STV-016 |
| 레이아웃 `data-nav` + `sitemap.html` | 메뉴는 사이트맵에만 | STV-035 |
| `data-variant="primary"`, `data-size` | `class="btn-primary"` | STP-005 |
| `<!-- @override class="…" -->` | style.css 컴포넌트 클래스 | STL-001 |
| 페이지에 `data-outlet`·`data-nav`, 레이아웃에 `data-fetch` 등 | 파일 종류마다 어휘가 다르다 | STP-006 |
| `<main>` 두 개, 뿌리 밖 글자 | 뿌리 하나 | STP-009 |
| `frontend/pages/x.html` | `frontend/x.html` | STP-010 |

틀린 예(검사에서 걸린다):

```html
<main>
  <div class="flex p-4">
    <h1 data-bind="title" style="color: red"></h1>
    <p data-state="status == 'draft'">임시</p>
    <input data-field="title" required>
  </div>
</main>
```

바르게:

```html ok frontend/post-draft.html
<main data-route="/posts/:PostID/draft">
  <article data-fetch="GetPost" data-param-id="route.PostID" class="post-card">
    <h1 data-bind="title"></h1>
    <p data-state="status = draft">임시</p>
    <form data-action="UpdatePost" data-param-id="route.PostID">
      <input data-field="title">
    </form>
  </article>
</main>
```
