package main

/*
  #include <mach/mach.h>
*/
import "C"
import (
	"log"
	"time"
	"unsafe"
)

func GetTotalCPUUtilPercent() float64 {
	var hostCPULoadInfo C.host_cpu_load_info_data_t
	count := C.mach_msg_type_number_t(C.HOST_CPU_LOAD_INFO_COUNT)

	getTickCounts := func() (int, int, int, int) {
		kr := C.host_statistics(
			C.host_t(C.mach_host_self()),
			C.HOST_CPU_LOAD_INFO,
			C.host_info_t(unsafe.Pointer(&hostCPULoadInfo)),
			&count,
		)
		if kr != C.KERN_SUCCESS {
			log.Fatalf("host_statistics failed: %d", kr)
		}

		return int(hostCPULoadInfo.cpu_ticks[C.CPU_STATE_USER]),
			int(hostCPULoadInfo.cpu_ticks[C.CPU_STATE_SYSTEM]),
			int(hostCPULoadInfo.cpu_ticks[C.CPU_STATE_IDLE]),
			int(hostCPULoadInfo.cpu_ticks[C.CPU_STATE_NICE])
	}

	userTicks1, systemTicks1, idleTicks1, niceTicks1 := getTickCounts()
	time.Sleep(time.Second)
	userTicks2, systemTicks2, idleTicks2, niceTicks2 := getTickCounts()

	userDelta := uint64(userTicks2 - userTicks1)
	systemDelta := uint64(systemTicks2 - systemTicks1)
	idleDelta := uint64(idleTicks2 - idleTicks1)
	niceDelta := uint64(niceTicks2 - niceTicks1)

	nonIdleDelta := userDelta + systemDelta + niceDelta
	totalDelta := uint64(nonIdleDelta + idleDelta)

	return float64(nonIdleDelta) / float64(totalDelta) * 100
}
