//ff:type feature=stml type=model
//ff:what GuardKind — 조건식 노드 종류(논리, 부정, 비교, 생애주기, 참 여부, 괄호)
package stml

// GuardKind is the variant of a GuardExpr node.
type GuardKind string

// Guard node kinds.
const (
	GuardBinary    GuardKind = "binary"    // Left Op Right, Op "&&" or "||"
	GuardNot       GuardKind = "not"       // "!" Operand
	GuardCompare   GuardKind = "compare"   // Ref Op Value, Op = != > < >= <=
	GuardLifecycle GuardKind = "lifecycle" // Ref "." Lifecycle
	GuardTruthy    GuardKind = "truthy"    // Ref alone
	GuardGroup     GuardKind = "group"     // "(" Operand ")"
)
