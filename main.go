package main

import (
	"fmt"
	"time"
	"uart-go/uart"
)

func main() {
	u, err := uart.New("/dev/ttyS0")
	if err != nil {
		panic(err)
	}
	defer u.Close()

	u.StartReader()

	time.Sleep(100 * time.Millisecond)

	fmt.Println("=== STARTING SPEED TEST (2 seconds) ===")

	result := u.RunSpeedTest(2 * time.Second)

	fmt.Println("\n=== RESULT ===")
	fmt.Printf("Total responses: %d\n", result.Count)
	fmt.Printf("Average response time: %.2f ms\n", result.AvgMs)

	if result.AvgMs <= 10 {
		fmt.Println("✅ Devices meet 10 ms requirement")
	} else {
		fmt.Println("❌ Devices are slower than 10 ms")
	}
}
