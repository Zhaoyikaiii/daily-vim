package zedkeys

import (
	"regexp"
	"runtime"
	"strings"
)

var contextTokens = regexp.MustCompile(`[[:alnum:]_-]+|&&|\|\||==|!=|[^[:space:]]`)
var contextName = regexp.MustCompile(`^[[:alnum:]_-]+$`)

// The focus path for a Go lesson is Workspace > Pane > Editor. Zed gives
// bindings on deeper nodes priority. An unqualified binding uses the leaf.
const (
	workspaceDepth = 1
	paneDepth      = 2
	editorDepth    = 3
)

func editorScope(expr string) (depth int, certain bool) {
	if strings.TrimSpace(expr) == "" {
		return editorDepth, true
	}
	tokens := contextTokens.FindAllString(expr, 129)
	if len(tokens) > 128 {
		return -1, false
	}
	test := parseContext(tokens)
	if test == nil {
		return -1, false
	}
	for depth := editorDepth; depth >= workspaceDepth; depth-- {
		if test(workspaceDepth, depth, editorDepth) {
			return depth, true
		}
	}
	return -1, true
}

// at is the candidate node. first and last bound the path examined by !.
type contextTest func(first, at, last int) bool

var precedence = map[string]int{">": 1, "||": 2, "&&": 3, "==": 4, "!=": 4}

func parseContext(tokens []string) contextTest {
	if len(tokens) == 0 {
		return nil
	}
	level, split, lowest := 0, -1, 5
	for i, tok := range tokens {
		switch tok {
		case "(":
			level++
		case ")":
			level--
			if level < 0 {
				return nil
			}
		default:
			if p := precedence[tok]; level == 0 && p > 0 && p <= lowest {
				split, lowest = i, p
			}
		}
	}
	if level != 0 {
		return nil
	}
	if lowest == 4 {
		if len(tokens) != 3 || split != 1 || !contextName.MatchString(tokens[2]) {
			return nil
		}
		return compareAttribute(tokens[0], tokens[1], tokens[2])
	}
	if split >= 0 {
		return joinContext(tokens[split], parseContext(tokens[:split]), parseContext(tokens[split+1:]))
	}
	if tokens[0] == "(" && tokens[len(tokens)-1] == ")" {
		return parseContext(tokens[1 : len(tokens)-1])
	}
	if tokens[0] == "!" {
		child := parseContext(tokens[1:])
		if child == nil {
			return nil
		}
		return func(first, at, last int) bool {
			for node := first; node <= last; node++ {
				if child(first, node, last) {
					return false
				}
			}
			return true
		}
	}
	if len(tokens) != 1 {
		return nil
	}
	return matchIdentifier(tokens[0])
}

func joinContext(op string, left, right contextTest) contextTest {
	if left == nil || right == nil {
		return nil
	}
	return func(first, at, last int) bool {
		switch op {
		case "&&":
			return left(first, at, last) && right(first, at, last)
		case "||":
			return left(first, at, last) || right(first, at, last)
		default: // An ancestor > a descendant, with the child path starting after the match.
			for node := first; node < at; node++ {
				if left(first, node, last) {
					return right(node+1, at, at)
				}
			}
			return false
		}
	}
}

func matchIdentifier(name string) contextTest {
	var depth int
	switch name {
	case "Workspace":
		depth = workspaceDepth
	case "Pane":
		depth = paneDepth
	case "Editor", "VimControl":
		depth = editorDepth
	case "Terminal", "Dock", "ProjectPanel", "menu", "helix_mode":
		// These contexts are absent while editing a lesson in Normal mode.
	default:
		return nil
	}
	return func(_, at, _ int) bool { return at == depth }
}

func compareAttribute(name, op, value string) contextTest {
	depth, actual := editorDepth, ""
	switch name {
	case "mode":
		actual = "full"
	case "vim_mode":
		actual = "normal"
	case "extension":
		actual = "go"
	case "os":
		depth, actual = workspaceDepth, runtime.GOOS
		switch actual {
		case "darwin":
			actual = "macos"
		case "freebsd":
			actual = "linux"
		}
	default:
		return nil
	}
	return func(_, at, _ int) bool {
		equal := at == depth && actual == value
		return equal == (op == "==")
	}
}
