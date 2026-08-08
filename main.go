package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := flag.String("dir", "", "在这个目录下递归找匹配的文件，不给就从标准输入读路径")
	invert := flag.Bool("v", false, "反选，输出不匹配的")
	count := flag.Bool("c", false, "只输出匹配的条数")
	test := flag.String("t", "", "直接测一个字符串匹不匹配，匹配退出码 0，不匹配 2")

	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `go-glob - 通配符匹配，支持 ** 跨目录

匹配目录下的文件:
  go-glob -dir . "**/*.go"

从标准输入过滤路径:
  type files.txt | go-glob "src/**/*_test.go"

只想测一下某个模式:
  go-glob -t "src/a/b.go" "src/**/*.go"

支持的语法:
  *      匹配任意字符，但不跨 /
  ?      匹配单个字符
  **     匹配任意多层目录，包括零层
  [abc]  匹配括号里任一个字符
  [a-z]  匹配区间内的字符
  [!abc] 取反

参数:
`)
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	p, err := Compile(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "模式有问题:", err)
		os.Exit(1)
	}

	if *test != "" {
		if p.Match(*test) {
			fmt.Printf("%s 匹配 %s\n", *test, p)
			return
		}
		fmt.Printf("%s 不匹配 %s\n", *test, p)
		os.Exit(2)
	}

	var paths []string
	if *root != "" {
		paths, err = walk(*root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "遍历目录出错:", err)
			os.Exit(1)
		}
	} else {
		paths, err = readLines(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "读输入出错:", err)
			os.Exit(1)
		}
	}

	n := 0
	for _, s := range paths {
		if p.Match(s) == !*invert {
			n++
			if !*count {
				fmt.Println(s)
			}
		}
	}
	if *count {
		fmt.Println(n)
	}
	if n == 0 {
		os.Exit(2)
	}
}

func walk(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// 单个目录没权限就跳过，别整个中断
			fmt.Fprintf(os.Stderr, "跳过 %s: %v\n", path, err)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out, err
}

func readLines(f *os.File) ([]string, error) {
	var out []string
	sc := bufio.NewScanner(f)
	// 路径可能很长，默认 64KB 的缓冲不一定够
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			out = append(out, line)
		}
	}
	return out, sc.Err()
}
