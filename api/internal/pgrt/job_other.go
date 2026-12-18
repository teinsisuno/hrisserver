//go:build !windows

package pgrt

import "io"

func ensureChildDiesWithProcess(io.Writer) {}
