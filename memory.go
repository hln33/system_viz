package main

/*
  #include <mach/mach.h>
*/
import "C"

import (
	"log"
	"unsafe"

	"golang.org/x/sys/unix"
)

func GetTotalMemory() uint64 {
	totalMem, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		log.Fatalf("ERROR FETCHING TOTAL MEMORY: %v", err)
	}

	return totalMem
}

func GetMemoryUsed() uint64 {
	var vmStat C.vm_statistics64_data_t
	count := C.mach_msg_type_number_t(C.HOST_VM_INFO64_COUNT)

	kr := C.host_statistics64(
		C.host_t(C.mach_host_self()),
		C.HOST_VM_INFO64,
		C.host_info64_t(unsafe.Pointer(&vmStat)),
		&count,
	)
	if kr != C.KERN_SUCCESS {
		log.Fatalf("host_statistics64 failed: %d", kr)
	}

	pagesInUse := vmStat.active_count + vmStat.wire_count + vmStat.compressor_page_count
	return uint64(pagesInUse) * uint64(unix.Getpagesize())
}
