package runner

import (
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

func (s luaFileStamp) sameContents(other luaFileStamp, hostFile bool) bool {
	return s.sameMetadata(other.info, hostFile) && s.hasDigest == other.hasDigest && s.digest == other.digest
}

type luaWatcher struct {
	env        *luaEnvironment
	good       map[string]luaFileStamp
	observed   map[string]luaFileStamp
	digest     luaFingerprinter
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
		sameMetadata := previous.sameMetadata(info, w.env.hostFiles())
		canRead := info != nil && info.Mode().IsRegular() && info.Size() <= int64(previous.maxBytes)
		if sameMetadata && (!checkDigest || !canRead) {
			continue
		}
		next := luaFileStamp{info: info, maxBytes: previous.maxBytes}
		if canRead {
			next = w.digest.read(w.env, path, info, previous.maxBytes)
		}
		if !sameMetadata || !previous.sameContents(next, w.env.hostFiles()) {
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
