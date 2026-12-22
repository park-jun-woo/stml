## tangdown:주제

- 이 문서는 `app` 의 `Parse` 이다

## tangdown:참조

- `화면` 은 `consumer/pkg/command` 에서 참조한다
- `응답` 은 `tangstd/response` 에서 참조한다
- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `Parse 구문 오류가 있다` 는 {value: 맥락["parseErrors"], target: 0} 을 기준으로 하는 `비교`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `Parse 구문 중단` 의 경우에
  1. `Parse 구문 오류가 있다` 는 일반 규칙이다

## tangdown:업무

- `Parse` 를 한다면
  1. {dir: 맥락["request"]["dir"], base: "specs/frontend", sub: ""} 로 `화면`.`Read` 해서 {site: 맥락["site"], diagnostics: 맥락["parsed"]} 에 쓴다
  2. {diagnostics: 맥락["parsed"]} 로 `화면`.`Report` 해서 {errors: 맥락["parseErrors"]} 에 쓴다
  3. `Parse 구문 중단` 이면 `화면`.`Stop` 한다
  4. {site: 맥락["site"]} 로 `화면`.`JSON` 한다
  5. `응답`.`NoContent` 한다
