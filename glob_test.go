package main

import (
	"reflect"
	"strings"
	"testing"
)

func match(t *testing.T, pat, s string) bool {
	t.Helper()
	p, err := Compile(pat)
	if err != nil {
		t.Fatalf("编译 %q 失败: %v", pat, err)
	}
	return p.Match(s)
}

func TestStar(t *testing.T) {
	cases := []struct {
		pat, s string
		want   bool
	}{
		{"*.go", "main.go", true},
		{"*.go", "main.txt", false},
		{"*", "abc", true},
		{"a*c", "abc", true},
		{"a*c", "ac", true},
		{"a*c", "abbbc", true},
		{"a*c", "abcd", false},
		{"*abc*", "xxabcyy", true},
	}
	for _, c := range cases {
		if got := match(t, c.pat, c.s); got != c.want {
			t.Errorf("%q 匹配 %q 该是 %v，得到 %v", c.pat, c.s, c.want, got)
		}
	}
}

// * 不能跨目录，这是和 ** 的核心区别
func TestStarDoesNotCrossSlash(t *testing.T) {
	if match(t, "src/*.go", "src/a/b.go") {
		t.Error("* 不该跨过 /")
	}
	if !match(t, "src/*.go", "src/b.go") {
		t.Error("同一层该匹配上")
	}
}

func TestDoubleStar(t *testing.T) {
	cases := []struct {
		pat, s string
		want   bool
	}{
		{"**/*.go", "main.go", true},         // ** 吃零层
		{"**/*.go", "a/main.go", true},       // 吃一层
		{"**/*.go", "a/b/c/main.go", true},   // 吃多层
		{"src/**/*.go", "src/main.go", true}, // 中间的 ** 吃零层
		{"src/**/*.go", "src/a/b/main.go", true},
		{"src/**/*.go", "lib/main.go", false},
		{"**", "a/b/c", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/**/b", "a/x/y/c", false},
	}
	for _, c := range cases {
		if got := match(t, c.pat, c.s); got != c.want {
			t.Errorf("%q 匹配 %q 该是 %v，得到 %v", c.pat, c.s, c.want, got)
		}
	}
}

func TestQuestion(t *testing.T) {
	if !match(t, "a?c", "abc") {
		t.Error("? 该匹配单字符")
	}
	if match(t, "a?c", "ac") {
		t.Error("? 必须吃掉一个字符")
	}
	if match(t, "a?c", "abbc") {
		t.Error("? 只吃一个字符")
	}
	// ? 也不该跨 /
	if match(t, "a?c", "a/c") {
		t.Error("? 不该匹配 /")
	}
}

func TestCharClass(t *testing.T) {
	cases := []struct {
		pat, s string
		want   bool
	}{
		{"[abc]x", "ax", true},
		{"[abc]x", "dx", false},
		{"[a-z]x", "mx", true},
		{"[a-z]x", "Mx", false},
		{"[0-9]*", "3abc", true},
		{"[!abc]x", "dx", true},
		{"[!abc]x", "ax", false},
		{"[^abc]x", "dx", true},
		{"file[0-9][0-9].txt", "file42.txt", true},
		{"file[0-9][0-9].txt", "file4.txt", false},
	}
	for _, c := range cases {
		if got := match(t, c.pat, c.s); got != c.want {
			t.Errorf("%q 匹配 %q 该是 %v，得到 %v", c.pat, c.s, c.want, got)
		}
	}
}

// 写反的区间该匹配不上任何东西，而不是静默匹配所有
func TestReversedRange(t *testing.T) {
	if match(t, "[z-a]x", "mx") {
		t.Error("z-a 是空区间，不该匹配上")
	}
}

// 没闭合的 [ 该在编译时报错，不该等到匹配才炸
func TestUnclosedClass(t *testing.T) {
	for _, p := range []string{"[abc", "a[b-", "[!abc"} {
		if _, err := Compile(p); err == nil {
			t.Errorf("%q 该报错", p)
		}
	}
}

func TestEmptyPattern(t *testing.T) {
	if _, err := Compile(""); err == nil {
		t.Error("空模式该报错")
	}
}

// 反斜杠路径要能匹配，Windows 上很常见
func TestBackslashPath(t *testing.T) {
	if !match(t, "src/**/*.go", `src\a\b.go`) {
		t.Error("反斜杠路径该被规范化后匹配上")
	}
	if !match(t, `src\*.go`, "src/a.go") {
		t.Error("模式里的反斜杠也该规范化")
	}
}

// 大量连续的 * 曾经会让朴素递归指数爆炸，这里用回溯迭代，得跑得动
func TestManyStarsNoBlowup(t *testing.T) {
	pat := strings.Repeat("a*", 20) + "b"
	s := strings.Repeat("a", 60)
	// 结果是 false，关键是它得在瞬间返回而不是卡死
	if match(t, pat, s) {
		t.Error("结尾没有 b，不该匹配")
	}
	if !match(t, pat, s+"b") {
		t.Error("结尾有 b 该匹配上")
	}
}

func TestSegmentCountMismatch(t *testing.T) {
	if match(t, "a/b", "a/b/c") {
		t.Error("段数不够不该匹配")
	}
	if match(t, "a/b/c", "a/b") {
		t.Error("模式段更多不该匹配")
	}
}

// 模式尾巴上的 * 可以匹配空
func TestTrailingStarMatchesEmpty(t *testing.T) {
	if !match(t, "abc*", "abc") {
		t.Error("结尾的 * 该能匹配空")
	}
	if !match(t, "abc***", "abc") {
		t.Error("多个连续 * 也该能匹配空")
	}
}

func TestFilterPaths(t *testing.T) {
	p, err := Compile("**/*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	in := []string{
		"main.go", "main_test.go",
		"pkg/a.go", "pkg/a_test.go",
		"pkg/sub/b_test.go", "README.md",
	}
	want := []string{"main_test.go", "pkg/a_test.go", "pkg/sub/b_test.go"}
	if got := FilterPaths(p, in); !reflect.DeepEqual(got, want) {
		t.Errorf("过滤结果不对: %v", got)
	}
}

func TestExactMatch(t *testing.T) {
	if !match(t, "go.mod", "go.mod") {
		t.Error("完全一样该匹配")
	}
	if match(t, "go.mod", "go.sum") {
		t.Error("不一样不该匹配")
	}
}
