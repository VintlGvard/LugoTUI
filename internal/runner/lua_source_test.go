package runner

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func TestScopedLuaSources(t *testing.T) {
	dir := t.TempDir()
	putLuaFile(t, filepath.Join(dir, "app.lua"), `return {view=ui.text{text=require("label")}}`)
	putLuaFile(t, filepath.Join(dir, "label.lua"), `return "safe"`)
	for _, options := range []Options{
		{LuaRoot: &dir, AppFile: "app.lua"},
		{LuaFS: fstest.MapFS{"app.lua": {Data: []byte(`return {view=ui.text{text=require("label")}}`)}, "label.lua": {Data: []byte(`return "safe"`)}}, AppFile: "app.lua"},
		{LuaRoot: &dir, Source: `return {view=ui.text{text=require("label")}}`},
	} {
		options.Check = true
		if err := RunOptions(options); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"../app.lua", "/app.lua", `C:\app.lua`, `C:app.lua`, "a/../app.lua", "a//app.lua", "app.so", "a\x00.lua"} {
		if err := RunOptions(Options{LuaRoot: &dir, AppFile: file, Check: true}); err == nil || !strings.Contains(err.Error(), "relative") {
			t.Fatalf("entry %q: %v", file, err)
		}
	}
	for _, name := range []string{"../outside", "/etc/passwd", `C:\a`, `C:a`, `a/b`, "a..b", "a\x00b", "a．b"} {
		source := "require(" + luaLongString(name) + "); return {view=ui.text{}}"
		if err := RunOptions(Options{LuaRoot: &dir, Source: source, Check: true}); err == nil || !strings.Contains(err.Error(), "invalid Lua module name") {
			t.Fatalf("module %q: %v", name, err)
		}
	}
}

func TestRootRejectsOutsideSymlinks(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	putLuaFile(t, filepath.Join(outside, "other.lua"), `return "outside"`)
	if err := os.Symlink(filepath.Join(outside, "other.lua"), filepath.Join(root, "entry.lua")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "nested")); err != nil {
		t.Fatal(err)
	}
	putLuaFile(t, filepath.Join(root, "value.lua"), `return "inside"`)
	if err := os.Symlink("value.lua", filepath.Join(root, "alias.lua")); err != nil {
		t.Fatal(err)
	}
	env, err := openLuaEnvironment(Options{LuaRoot: &root, AppFile: "entry.lua"})
	if err != nil {
		t.Fatal(err)
	}
	defer env.close()
	for _, path := range []string{"entry.lua", "nested/other.lua", "../other.lua"} {
		if data, err := (luaSourceBatch{env: env}).read(context.Background(), path, 128); err == nil || data != "" {
			t.Fatalf("read outside root: %q, %v", data, err)
		}
	}
	if data, err := (luaSourceBatch{env: env}).read(context.Background(), "alias.lua", 128); err != nil || data != `return "inside"` {
		t.Fatalf("in-tree symlink: %q, %v", data, err)
	}
}

func TestRootStaysPinnedAfterRename(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "root")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	putLuaFile(t, filepath.Join(dir, "value.lua"), "original")
	env, err := openLuaEnvironment(Options{LuaRoot: &dir, AppFile: "value.lua"})
	if err != nil {
		t.Fatal(err)
	}
	defer env.close()
	if err := os.Rename(dir, filepath.Join(parent, "moved")); err != nil {
		t.Skipf("platform does not allow renaming open root: %v", err)
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	putLuaFile(t, filepath.Join(dir, "value.lua"), "replacement")
	if data, err := (luaSourceBatch{env: env}).read(context.Background(), "value.lua", 128); err != nil || data != "original" {
		t.Fatalf("root was redirected: %q, %v", data, err)
	}
}

func TestRootConcurrentPathChanges(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	putLuaFile(t, filepath.Join(outside, "value.lua"), "outside")
	putLuaFile(t, filepath.Join(dir, "inside.lua"), "inside")
	target := filepath.Join(dir, "value.lua")
	if err := os.Symlink("inside.lua", target); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	for _, path := range []string{"inside.lua", filepath.Join(outside, "value.lua")} {
		tmp := filepath.Join(dir, "new.lua")
		if err := os.Symlink(path, tmp); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, target); err != nil {
			t.Skipf("platform does not support replacing symlink: %v", err)
		}
	}
	env, err := openLuaEnvironment(Options{LuaRoot: &dir, AppFile: "value.lua"})
	if err != nil {
		t.Fatal(err)
	}
	defer env.close()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		swaps := 0
		for i := 0; i < 250; i++ {
			link := "inside.lua"
			if i%2 == 0 {
				link = filepath.Join(outside, "value.lua")
			}
			tmp := filepath.Join(dir, "temp.lua")
			if err := os.Symlink(link, tmp); err != nil {
				t.Error(err)
				return
			}
			var renameErr error
			for attempt := 0; attempt < 50; attempt++ {
				renameErr = os.Rename(tmp, target)
				if renameErr == nil || goruntime.GOOS != "windows" || !errors.Is(renameErr, os.ErrPermission) {
					break
				}
				goruntime.Gosched()
			}
			if renameErr != nil {
				_ = os.Remove(tmp)
				if goruntime.GOOS == "windows" && errors.Is(renameErr, os.ErrPermission) {
					continue
				}
				t.Error(renameErr)
				return
			}
			swaps++
		}
		if swaps == 0 {
			t.Error("expected at least one concurrent symlink swap")
		}
	}()
	defer wg.Wait()
	for i := 0; i < 500; i++ {
		if data, err := (luaSourceBatch{env: env}).read(context.Background(), "value.lua", 128); err == nil && data != "inside" {
			t.Fatalf("unexpected source %q", data)
		}
	}
}

func TestScopedReadBoundsActualBytes(t *testing.T) {
	dir := fstest.MapFS{"value.lua": {Data: []byte("12345")}}
	env := &luaEnvironment{fsys: undersizedFS{dir}}
	batch := luaSourceBatch{env: env}
	if data, err := batch.read(context.Background(), "value.lua", 4); err == nil || data != "" {
		t.Fatalf("accepted understated size: %q, %v", data, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := batch.read(ctx, "value.lua", 5); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read: %v", err)
	}
}

type undersizedFS struct{ fs.FS }
type undersizedFile struct{ fs.File }
type undersizedInfo struct{ fs.FileInfo }

func (u undersizedFS) Open(path string) (fs.File, error) {
	f, err := u.FS.Open(path)
	if err != nil {
		return nil, err
	}
	return undersizedFile{f}, nil
}

func (u undersizedFile) Stat() (fs.FileInfo, error) {
	info, err := u.File.Stat()
	if err != nil {
		return nil, err
	}
	return undersizedInfo{info}, nil
}

func (undersizedInfo) Size() int64 { return 0 }

func putLuaFile(t testing.TB, filename, content string) {
	t.Helper()
	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func luaLongString(value string) string { return "[=[" + value + "]=]" }
