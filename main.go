package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 10; i++ {
		totalMem := GetTotalMemory()
		memUsed := GetMemoryUsed()
		cpuUtilPercent := GetTotalCPUUtilPercent()

		fmt.Println("--- SYSTEM INFO ---")
		fmt.Printf("TOTAL MEMORY ON MACHINE: %v GiB\n", totalMem/1024/1024/1024)
		fmt.Printf("MEMORY USED PERCENTAGE: %.4f%%\n", float64(memUsed)/float64(totalMem)*100)
		fmt.Printf("CPU UTILIZATION: %.4f%%\n", cpuUtilPercent)
		fmt.Println("---")

		time.Sleep(time.Second)
		fmt.Print("\033[5A") // move cursor up 5 lines to overwrite existing lines
	}
}
