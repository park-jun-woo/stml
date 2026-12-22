//ff:type feature=react type=model
//ff:what dependency — package.json 의존성 한 줄(패키지 이름, 버전 범위)
package react

// dependency is one package.json dependency line.
type dependency struct {
	Name    string // npm package name
	Version string // version range as written
}
