package main

import (
	"errors"
	"strings"
)

// 支持 * ? [abc] [a-z] [!abc] 和 ** 的通配匹配。
// 标准库的 path/filepath.Match 不支持 **，跨目录匹配用不了，所以自己写一个。
type Pattern struct {
	raw      string
	segments []string // 按 / 切开的模式段
	sep      byte
}

var (
	ErrEmptyPattern = errors.New("模式是空的")
	ErrBadClass     = errors.New("字符集 [ 没有闭合")
)

func Compile(p string) (*Pattern, error) {
	if p == "" {
		return nil, ErrEmptyPattern
	}
	if err := checkClasses(p); err != nil {
		return nil, err
	}
	// Windows 上路径用反斜杠，统一成 / 处理
	p = strings.ReplaceAll(p, "\\", "/")
	return &Pattern{raw: p, segments: strings.Split(p, "/"), sep: '/'}, nil
}

// 提前检查 [ ] 配不配对，不然匹配时才发现就晚了
func checkClasses(p string) error {
	for i := 0; i < len(p); i++ {
		if p[i] != '[' {
			continue
		}
		j := i + 1
		if j < len(p) && (p[j] == '!' || p[j] == '^') {
			j++
		}
		// 紧跟在 [ 后面的 ] 是字面量
		if j < len(p) && p[j] == ']' {
			j++
		}
		for j < len(p) && p[j] != ']' {
			j++
		}
		if j >= len(p) {
			return ErrBadClass
		}
		i = j
	}
	return nil
}

func (p *Pattern) String() string { return p.raw }

func (p *Pattern) Match(name string) bool {
	name = strings.ReplaceAll(name, "\\", "/")
	return matchSegments(p.segments, strings.Split(name, "/"))
}

// 按路径段匹配，** 可以吃掉任意多段（包括零段）
func matchSegments(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			// ** 在末尾，剩下的全吃掉
			if len(pat) == 1 {
				return true
			}
			// 试着让 ** 吃 0 段、1 段……直到匹配上
			for i := 0; i <= len(name); i++ {
				if matchSegments(pat[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if !matchOne(pat[0], name[0]) {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}

// 单段匹配，* 不跨 /（这一层已经切好段了所以不用管）
func matchOne(pat, s string) bool {
	// 迭代写法，记住上一个 * 的位置回溯，避免递归爆栈
	var star = -1
	var backtrack int
	pi, si := 0, 0

	for si < len(s) {
		switch {
		case pi < len(pat) && pat[pi] == '*':
			star = pi
			backtrack = si
			pi++
		case pi < len(pat) && pat[pi] == '?':
			pi++
			si++
		case pi < len(pat) && pat[pi] == '[':
			ok, next := matchClass(pat, pi, s[si])
			if !ok {
				if star < 0 {
					return false
				}
				pi = star + 1
				backtrack++
				si = backtrack
				continue
			}
			pi = next
			si++
		case pi < len(pat) && pat[pi] == s[si]:
			pi++
			si++
		default:
			if star < 0 {
				return false
			}
			// 让上一个 * 多吃一个字符再试
			pi = star + 1
			backtrack++
			si = backtrack
		}
	}

	// 模式尾巴上剩的 * 可以匹配空
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	return pi == len(pat)
}

// 返回是否匹配，以及字符集结束后的下标
func matchClass(pat string, i int, c byte) (bool, int) {
	i++ // 跳过 [
	neg := false
	if i < len(pat) && (pat[i] == '!' || pat[i] == '^') {
		neg = true
		i++
	}

	matched := false
	first := true
	for i < len(pat) {
		// 第一个位置的 ] 当字面量
		if pat[i] == ']' && !first {
			i++
			break
		}
		first = false

		// a-z 这种区间
		if i+2 < len(pat) && pat[i+1] == '-' && pat[i+2] != ']' {
			lo, hi := pat[i], pat[i+2]
			// 写反了的区间（z-a）按空区间处理，不要静默匹配上
			if lo <= hi && c >= lo && c <= hi {
				matched = true
			}
			i += 3
			continue
		}
		if pat[i] == c {
			matched = true
		}
		i++
	}
	if neg {
		return !matched, i
	}
	return matched, i
}

// 从一堆路径里挑出匹配的
func FilterPaths(p *Pattern, paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, s := range paths {
		if p.Match(s) {
			out = append(out, s)
		}
	}
	return out
}
