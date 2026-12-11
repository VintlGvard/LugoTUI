package runner

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"unicode"

	"github.com/VintlGvard/LugoTUI/internal/assets"
	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
)

type luaEnvironment struct {
	root *os.Root
	fsys fs.FS
}

var errLuaSourceLimit = errors.New("combined Lua source exceeds 1 MiB")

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

func (e *luaEnvironment) stat(path string) (fs.FileInfo, error) {
	if e == nil {
		return os.Stat(path)
	}
	local, err := localLuaPath(path)
	if err != nil {
		return nil, err
	}
	if e.root == nil {
		return fs.Stat(e.fsys, path)
	}
	return e.root.Stat(local)
}

func (e *luaEnvironment) open(path string) (fs.File, error) {
	if e == nil {
		return os.OpenFile(path, luaReadFlags, 0)
	}
	local, err := localLuaPath(path)
	if err != nil {
		return nil, err
	}
	if e.root == nil {
		return e.fsys.Open(path)
	}
	return e.root.OpenFile(local, luaReadFlags, 0)
}

type luaSourceBatch struct {
	env   *luaEnvironment
	files map[string]luaFileStamp
}

func newLuaSourceBatch(options Options, env *luaEnvironment) luaSourceBatch {
	batch := luaSourceBatch{env: env}
	if options.AppFile != "" || env != nil {
		batch.files = make(map[string]luaFileStamp)
	}
	return batch
}

func (b luaSourceBatch) modules() scriptlua.ModuleReader {
	if b.env == nil {
		return nil
	}
	return b.read
}

func (b luaSourceBatch) entry(options Options) (string, error) {
	if options.Source != "" {
		if len(options.Source) > core.MaxText {
			return "", errors.New("application source exceeds 1 MiB")
		}
		return options.Source, nil
	}
	if options.AppFile == "" {
		return assets.DemoSource, nil
	}
	return b.read(context.Background(), options.AppFile, core.MaxText)
}

func (b luaSourceBatch) read(ctx context.Context, path string, remaining int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, info, err := b.env.readBytes(ctx, path, remaining)
	if b.files != nil {
		stamp := luaFileStamp{info: info, maxBytes: remaining}
		if err == nil {
			stamp.digest, stamp.hasDigest = sha256.Sum256(data), true
			stamp.maxBytes = len(data)
		}
		if earlier, ok := b.files[path]; ok && !earlier.sameContents(stamp, b.env.hostFiles()) {
			return "", sourceChanged(path)
		}
		b.files[path] = stamp
	}
	if err != nil {
		return "", fmt.Errorf("Lua source %q: %w", path, err)
	}
	return string(data), nil
}

func sourceChanged(path string) error {
	return fmt.Errorf("Lua source %q changed while building; retry reload", path)
}

func (b luaSourceBatch) verify() error {
	var fingerprint luaFingerprinter
	for path, previous := range b.files {
		current := fingerprint.read(b.env, path, nil, previous.maxBytes)
		if !previous.sameContents(current, b.env.hostFiles()) {
			return sourceChanged(path)
		}
	}
	return nil
}

func (e *luaEnvironment) hostFiles() bool { return e == nil || e.root != nil }

func (e *luaEnvironment) readBytes(ctx context.Context, path string, remaining int) ([]byte, fs.FileInfo, error) {
	file, info, err := e.openRegular(path, nil, remaining)
	if err != nil {
		return nil, info, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(remaining)+1))
	if err != nil {
		return nil, info, err
	}
	if len(data) > remaining {
		return nil, info, errLuaSourceLimit
	}
	if err := ctx.Err(); err != nil {
		return nil, info, err
	}
	return data, info, nil
}

func (e *luaEnvironment) openRegular(path string, before fs.FileInfo, maxBytes int) (fs.File, fs.FileInfo, error) {
	if before == nil && e.hostFiles() {
		info, err := e.stat(path)
		if err != nil {
			return nil, nil, err
		}
		before = info
	}
	if before != nil && !before.Mode().IsRegular() {
		return nil, before, errors.New("Lua source must be a regular file")
	}
	file, err := e.open(path)
	if err != nil {
		if e != nil && e.root == nil {
			before, _ = fs.Stat(e.fsys, path)
		}
		return nil, before, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, before, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, info, errors.New("Lua source must be a regular file")
	}
	if info.Size() > int64(maxBytes) {
		file.Close()
		return nil, info, errLuaSourceLimit
	}
	return file, info, nil
}
