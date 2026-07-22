package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- SYSTEM INFO ---")

	totalMem := GetTotalMemory()
	fmt.Printf("TOTAL MEMORY ON MACHINE: %v GiB\n", totalMem/1024/1024/1024)

	memUsed := GetMemoryUsed()
	fmt.Printf("MEMORY USED PERCENTAGE: %.4f%%\n", float64(memUsed)/float64(totalMem)*100)

	cpuUtilPercent := GetTotalCPUUtilPercent()
	fmt.Printf("CPU UTILIZATION: %.4f%%\n", cpuUtilPercent)
}
