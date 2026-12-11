package runner

import (
	"crypto/sha256"
	"hash"
	"io"
	"io/fs"
)

type luaFingerprinter struct {
	hash hash.Hash
	buf  []byte
}

func (f *luaFingerprinter) read(env *luaEnvironment, path string, before fs.FileInfo, maxBytes int) luaFileStamp {
	file, info, err := env.openRegular(path, before, maxBytes)
	stamp := luaFileStamp{info: info, maxBytes: maxBytes}
	if err != nil {
		return stamp
	}
	defer file.Close()
	if f.hash == nil {
		f.hash = sha256.New()
	} else {
		f.hash.Reset()
	}
	if size := min(maxBytes+1, 4096); len(f.buf) < size {
		f.buf = make([]byte, size)
	}
	n, err := io.CopyBuffer(f.hash, io.LimitReader(file, int64(maxBytes)+1), f.buf)
	if err == nil && n <= int64(maxBytes) {
		stamp.hasDigest = true
		f.hash.Sum(stamp.digest[:0])
	}
	return stamp
}
