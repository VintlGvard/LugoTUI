//go:build !windows

package runner

import "syscall"

const luaReadFlags = syscall.O_NONBLOCK
