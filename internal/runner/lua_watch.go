package runner

import (
	"context"
	"crypto/sha256"
	"io/fs"
	"maps"
	"os"
	"time"
)

const defaultHotReloadInterval = 150 * time.Millisecond

type luaFileStamp struct {
	info      fs.FileInfo
	digest    [sha256.Size]byte
	hasDigest bool
	maxBytes  int
}

func (s luaFileStamp) sameMetadata(info fs.FileInfo, hostFile bool) bool {
	if s.info == nil || info == nil {
		return s.info == nil && info == nil
	}
	return s.info.Size() == info.Size() && s.info.Mode() == info.Mode() &&
		s.info.ModTime().Equal(info.ModTime()) && (!hostFile || os.SameFile(s.info, info))
}

type luaWatcher struct {
	env        *luaEnvironment
	good       map[string]luaFileStamp
	observed   map[string]luaFileStamp
	ticks      uint8
	isDebounce bool
}

func hotReloadInterval(options Options) time.Duration {
	if options.Check || options.Snapshot || options.View != nil || options.ViewFunc != nil {
		return 0
	}
	if options.AppFile == "" && options.LuaFS == nil && options.LuaRoot == nil {
		return 0
	}
	if options.HotReloadInterval != nil {
		return *options.HotReloadInterval
	}
	if options.AppFile != "" && options.LuaFS == nil {
		return defaultHotReloadInterval
	}
	return 0
}

func (w *luaWatcher) record(files map[string]luaFileStamp, success bool) {
	if success {
		w.good = files
	}
	next := maps.Clone(files)
	if !success {
		for path := range w.good {
			if _, tried := next[path]; !tried {
				next[path] = w.observed[path]
			}
		}
	}
	w.observed = next
	w.isDebounce = false
}

func (w *luaWatcher) poll() bool {
	w.ticks++
	checkDigest := w.isDebounce || w.ticks%4 == 0
	changed := false
	for path, previous := range w.observed {
		info, _ := w.env.stat(path)
		sameMetadata := previous.sameMetadata(info, w.env == nil || w.env.root != nil)
		canRead := info != nil && info.Mode().IsRegular() && info.Size() <= int64(previous.maxBytes)
		if sameMetadata && (!checkDigest || !canRead) {
			continue
		}
		next := luaFileStamp{info: info, maxBytes: previous.maxBytes}
		if canRead {
			data, openedInfo, err := w.env.readBytes(context.Background(), path, previous.maxBytes)
			next.info = openedInfo
			if err == nil {
				next.digest, next.hasDigest = sha256.Sum256(data), true
			}
		}
		if !sameMetadata || previous.hasDigest != next.hasDigest || previous.digest != next.digest ||
			!previous.sameMetadata(next.info, w.env == nil || w.env.root != nil) {
			w.observed[path] = next
			changed = true
		}
	}
	if changed {
		w.isDebounce = true
		return false
	}
	return w.isDebounce
}
