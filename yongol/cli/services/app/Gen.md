## tangdown:주제

- 이 문서는 `app` 의 `Gen` 이다

## tangdown:참조

- `화면` 은 `consumer/pkg/command` 에서 참조한다
- `응답` 은 `tangstd/response` 에서 참조한다
- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `Gen 구문 오류가 있다` 는 {value: 맥락["parseErrors"], target: 0} 을 기준으로 하는 `비교`.`IsGreaterThan` 쓰는 규칙이다
- `Gen 검증 오류가 있다` 는 {value: 맥락["checkErrors"], target: 0} 을 기준으로 하는 `비교`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `Gen 구문 중단` 의 경우에
  1. `Gen 구문 오류가 있다` 는 일반 규칙이다

- `Gen 검증 중단` 의 경우에
  1. `Gen 검증 오류가 있다` 는 일반 규칙이다

## tangdown:업무

- `Gen` 를 한다면
  1. {dir: 맥락["request"]["dir"], base: "specs/dummy-study", sub: "frontend"} 로 `화면`.`Read` 해서 {site: 맥락["site"], diagnostics: 맥락["parsed"]} 에 쓴다
  2. {diagnostics: 맥락["parsed"]} 로 `화면`.`Report` 해서 {errors: 맥락["parseErrors"]} 에 쓴다
  3. `Gen 구문 중단` 이면 `화면`.`Stop` 한다
  4. {site: 맥락["site"]} 로 `화면`.`Inspect` 해서 {diagnostics: 맥락["validated"]} 에 쓴다
  5. {diagnostics: 맥락["validated"]} 로 `화면`.`Report` 해서 {errors: 맥락["checkErrors"]} 에 쓴다
  6. `Gen 검증 중단` 이면 `화면`.`Stop` 한다
  7. {site: 맥락["site"]} 로 `화면`.`Render` 해서 {files: 맥락["files"]} 에 쓴다
  8. {files: 맥락["files"], out: 맥락["request"]["out"], base: "artifacts/dummy-study/frontend"} 로 `화면`.`Save` 한다
  9. `응답`.`NoContent` 한다
