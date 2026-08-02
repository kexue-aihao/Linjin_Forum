package handler

import "testing"

func TestSlugify(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Go Language", "go-language"},
		{"  Hello  World  ", "hello-world"},
		{"ABC-123", "abc-123"},
		{"中文标签", ""}, // 非 ASCII 全部替换为连字符后 trim 为空
		{"a!@#b", "a-b"},
	}
	for _, c := range cases {
		if got := slugify(c.in); got != c.want {
			t.Errorf("slugify(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNonNegativeDelta(t *testing.T) {
	expr := nonNegativeDelta("like_count", -1)
	want := "CASE WHEN like_count + -1 < 0 THEN 0 ELSE like_count + -1 END"
	if expr != want {
		t.Errorf("nonNegativeDelta = %q, want %q", expr, want)
	}
	expr2 := nonNegativeDelta("post_count", 1)
	want2 := "CASE WHEN post_count + 1 < 0 THEN 0 ELSE post_count + 1 END"
	if expr2 != want2 {
		t.Errorf("nonNegativeDelta(+1) = %q, want %q", expr2, want2)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if !isUniqueViolation(errUnique) {
		t.Error("唯一约束错误应识别为 unique violation")
	}
	if isUniqueViolation(nil) {
		t.Error("nil 不应识别为 unique violation")
	}
	if isUniqueViolation(errOther) {
		t.Error("普通错误不应识别为 unique violation")
	}
}

var (
	errUnique = &testError{msg: "UNIQUE constraint failed: users.username"}
	errOther  = &testError{msg: "connection refused"}
)

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }
