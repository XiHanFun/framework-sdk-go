// Package conformance 供本仓库的测试读取规范的一致性向量与一致性档表：文件取自 spec/ 子模块，每个向量一个类型化入口。
// 只有测试引用它；规范给出的是 JSON，这里的类型由 SDK 自己定义（ADR-0404）。
package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// directory 找到规范的 conformance 目录：go test 在被测包的目录里运行，从那里往上找到 go.mod 所在的仓库根。
var directory = sync.OnceValues(func() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("conformance: find the repository root: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return filepath.Join(current, "spec", "conformance"), nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", errors.New("conformance: no go.mod above the working directory")
		}
		current = parent
	}
})

// Load 读取并解析一个向量文件；name 形如 "plugin/handshake-lines.json"。
func Load[T any](name string) (T, error) {
	return read[T]("vectors/" + name)
}

// Names 列出全部向量文件名（相对 vectors/，正斜杠分隔，升序）。
func Names() ([]string, error) {
	root, err := directory()
	if err != nil {
		return nil, err
	}
	var names []string
	// WalkDir 按字典序走，得到的就是升序
	err = fs.WalkDir(os.DirFS(root), "vectors", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".json") {
			names = append(names, strings.TrimPrefix(path, "vectors/"))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("conformance: list vectors (is the spec submodule checked out?): %w", err)
	}
	return names, nil
}

// read 读取并解析 conformance 目录下的一个 JSON 文件；子模块没有检出时文件不存在，照样报错，不跳过。
func read[T any](name string) (T, error) {
	var value T
	root, err := directory()
	if err != nil {
		return value, err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return value, fmt.Errorf("conformance: read %q (is the spec submodule checked out?): %w", name, err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("conformance: parse %q: %w", name, err)
	}
	return value, nil
}
