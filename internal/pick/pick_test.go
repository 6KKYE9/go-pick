package pick

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindByExt(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "c.go"), []byte("x"), 0o644)

	got, err := Find(dir, ".go", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("应找到 2 个 .go 文件，实际 %d", len(got))
	}
}

func TestFindByName(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test_foo.go"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "bar.go"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "test_baz.go"), []byte("x"), 0o644)

	got, err := Find(dir, "", "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("应找到 2 个含 test 的文件")
	}
}

func TestFindNested(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(sub, 0o755)
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(sub, "b.go"), []byte("x"), 0o644)

	got, err := Find(dir, ".go", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("递归扫描应找到 2 个 .go")
	}
}

func TestCopyFiles(t *testing.T) {
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "a.go"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(srcDir, "b.go"), []byte("world"), 0o644)

	entries, err := Find(srcDir, ".go", "")
	if err != nil {
		t.Fatal(err)
	}

	dstDir := t.TempDir()
	if err := CopyFiles(entries, dstDir); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dstDir, "a.go"))
	if string(data) != "hello" {
		t.Fatal("复制的文件内容不对")
	}
}

func TestMoveFiles(t *testing.T) {
	srcDir := t.TempDir()
	srcFile := filepath.Join(srcDir, "x.go")
	os.WriteFile(srcFile, []byte("move me"), 0o644)

	entries, err := Find(srcDir, ".go", "")
	if err != nil {
		t.Fatal(err)
	}

	dstDir := t.TempDir()
	if err := MoveFiles(entries, dstDir); err != nil {
		t.Fatal(err)
	}

	// 原文件不应存在
	if _, err := os.Stat(srcFile); err == nil {
		t.Fatal("移动后原文件还在")
	}

	data, _ := os.ReadFile(filepath.Join(dstDir, "x.go"))
	if string(data) != "move me" {
		t.Fatal("移动的文件内容不对")
	}
}
