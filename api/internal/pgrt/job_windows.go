//go:build windows

package pgrt

import (
	"fmt"
	"io"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	jobOnce   sync.Once
	jobErr    error
	jobHandle windows.Handle
)

// ensureChildDiesWithProcess memasukkan proses ini ke Job Object dengan
// KILL_ON_JOB_CLOSE. postgres.exe (anak pg_ctl) mewarisi job, sehingga mati
// bersama aplikasi bila proses induk crash/di-kill paksa.
func ensureChildDiesWithProcess(logger io.Writer) {
	jobOnce.Do(func() {
		job, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			jobErr = err
			return
		}
		var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
			jobErr = err
			return
		}
		if err := windows.AssignProcessToJobObject(job, windows.CurrentProcess()); err != nil {
			jobErr = err
			return
		}
		jobHandle = job
	})
	if jobErr != nil && logger != nil {
		fmt.Fprintf(logger, "pgrt: peringatan job object: %v\n", jobErr)
	}
}
