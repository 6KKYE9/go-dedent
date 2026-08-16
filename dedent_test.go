package dedent

import "testing"

func TestDedent(t *testing.T) {
	in := "    line one\n      line two\n    line three"
	want := "line one\n  line two\nline three"
	if got := Dedent(in); got != want {
		t.Errorf("Dedent=\n%q\nwant\n%q", got, want)
	}

	// 含空行不应影响最少缩进
	in = "  a\n\n  b"
	if got := Dedent(in); got != "a\n\nb" {
		t.Errorf("Dedent blank=\n%q", got)
	}

	// 已经顶格的不动
	in = "a\n  b"
	if got := Dedent(in); got != in {
		t.Errorf("Dedent noop=\n%q", got)
	}
}
