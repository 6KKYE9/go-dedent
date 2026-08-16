package dedent

import "strings"

// Dedent 去掉每一行公共的前导空白（空格和 tab 混着算，按字符数计，不折算 tab 宽度）。
// 全空行不参与计算最少缩进，但输出里保留为空白行。
func Dedent(s string) string {
	lines := strings.Split(s, "\n")
	// 找最小缩进（只看非空行）
	minIndent := -1
	for _, ln := range lines {
		if isBlank(ln) {
			continue
		}
		ind := leadingWS(ln)
		if minIndent == -1 || ind < minIndent {
			minIndent = ind
		}
	}
	if minIndent <= 0 {
		return s
	}
	var out []string
	for _, ln := range lines {
		if isBlank(ln) {
			out = append(out, "")
			continue
		}
		runes := []rune(ln)
		if len(runes) >= minIndent {
			out = append(out, string(runes[minIndent:]))
		} else {
			out = append(out, ln)
		}
	}
	return strings.Join(out, "\n")
}

func isBlank(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\r' {
			return false
		}
	}
	return true
}

func leadingWS(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' || r == '\t' {
			n++
		} else {
			break
		}
	}
	return n
}
