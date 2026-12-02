package core

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"
)

func now() time.Time { return time.Now() }

func nowNanos() int64 { return time.Now().UnixNano() }

func isConnectionRefused(err error) bool { return errors.Is(err, syscall.ECONNREFUSED) }

func isDeadline(err error) bool {
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}
