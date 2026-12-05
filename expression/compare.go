//ff:func feature=expression type=util control=selection
//ff:what compare — applies one of the eight tangl comparison operators (plus equals ignoring case) to (lhs, ok) and rhs
package expression

import (
	"fmt"
	"strings"
)

// compare applies a tangl comparison operator exactly as tangl's
// eval.compareVals / gen tanglCompareVal do: both sides are compared in
// their fmt "%v" string form, and a no-value lhs (ok=false) satisfies only
// "is empty". "equals ignoring case" is not a tangl operator: it is "equals"
// with strings.EqualFold (EqualsIgnoreCase). An unknown operator is false.
func compare(op string, lhs any, ok bool, rhs any) bool {
	switch op {
	case "is empty":
		return !ok || lhs == nil || fmt.Sprintf("%v", lhs) == ""
	case "is not empty":
		return ok && lhs != nil && fmt.Sprintf("%v", lhs) != ""
	case "equals":
		return ok && fmt.Sprintf("%v", lhs) == fmt.Sprintf("%v", rhs)
	case "equals ignoring case":
		return ok && strings.EqualFold(fmt.Sprintf("%v", lhs), fmt.Sprintf("%v", rhs))
	case "is in":
		return isMember(lhs, ok, rhs)
	case "is greater than", "is less than", "is at most", "is at least":
		return ok && compareNumeric(op, lhs, rhs)
	default:
		return false
	}
}
