package main

import (
	"flag"
	"fmt"
	"os"

	"go-pick/internal/pick"
)

func run() error {
	ext := flag.String("ext", "", "按扩展名筛选（含点号，如 .go）")
	name := flag.String("name", "", "按文件名包含的文字筛选")
	copyDir := flag.String("copy", "", "复制到目标目录")
	moveDir := flag.String("move", "", "移动到目标目录")
	flag.Parse()

	dir := "."
	if args := flag.Args(); len(args) > 0 {
		dir = args[0]
	}

	entries, err := pick.Find(dir, *ext, *name)
	if err != nil {
		return err
	}

	switch {
	case *copyDir != "":
		fmt.Printf("复制 %d 个文件到 %s\n", len(entries), *copyDir)
		return pick.CopyFiles(entries, *copyDir)
	case *moveDir != "":
		fmt.Printf("移动 %d 个文件到 %s\n", len(entries), *moveDir)
		return pick.MoveFiles(entries, *moveDir)
	default:
		for _, e := range entries {
			fmt.Println(e.Path)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
