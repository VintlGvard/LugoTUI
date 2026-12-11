package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"unicode"
)

type luaEnvironment struct {
	root *os.Root
	fsys fs.FS
}

func openLuaEnvironment(options Options) (*luaEnvironment, error) {
	if options.LuaRoot == nil && options.LuaFS == nil {
		return nil, nil
	}
	if options.LuaRoot != nil && options.LuaFS != nil {
		return nil, errors.New("WithLuaRoot and WithLuaFS are mutually exclusive")
	}
	if options.AppFile == "" && options.Source == "" {
		return nil, errors.New("Lua filesystem requires an explicit AppFile or Source")
	}
	if options.AppFile != "" {
		if _, err := localLuaPath(options.AppFile); err != nil {
			return nil, err
		}
	}
	if options.LuaRoot == nil {
		return &luaEnvironment{fsys: options.LuaFS}, nil
	}
	if *options.LuaRoot == "" {
		return nil, errors.New("WithLuaRoot requires a non-empty root directory")
	}
	switch goruntime.GOOS {
	case "js", "plan9", "wasip1":
		return nil, errors.New("WithLuaRoot is not supported on this platform")
	}
	root, err := os.OpenRoot(*options.LuaRoot)
	if err != nil {
		return nil, fmt.Errorf("open Lua root: %w", err)
	}
	return &luaEnvironment{root: root}, nil
}

func (e *luaEnvironment) close() error {
	if e != nil && e.root != nil {
		return e.root.Close()
	}
	return nil
}

func localLuaPath(path string) (string, error) {
	local, err := filepath.Localize(path)
	if err != nil || len(path) > 1024 || !strings.HasSuffix(path, ".lua") ||
		strings.ContainsAny(path, `\:`) || strings.ContainsFunc(path, unicode.IsControl) {
		return "", errors.New("expected a relative .lua path inside the Lua filesystem")
	}
	return local, nil
}

func (e *luaEnvironment) open(path string) (fs.File, error) {
	local, err := localLuaPath(path)
	if err != nil {
		return nil, err
	}
	if e.root == nil {
		return e.fsys.Open(path)
	}
	info, err := e.root.Stat(local)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("Lua source must be a regular file")
	}
	return e.root.OpenFile(local, luaReadFlags, 0)
}

func (e *luaEnvironment) read(ctx context.Context, path string, remaining int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	file, err := e.open(path)
	if err != nil {
		return "", fmt.Errorf("Lua source %q: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("Lua source must be a regular file")
	}
	if info.Size() > int64(remaining) {
		return "", errors.New("combined Lua source exceeds 1 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(remaining)+1))
	if err != nil {
		return "", err
	}
	if len(data) > remaining {
		return "", errors.New("combined Lua source exceeds 1 MiB")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return string(data), nil
}
