package uart

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

type UART struct {
	port string
	file *os.File

	sent           bool
	waitingStatus  bool
	currentAddress byte

	responseCount int
}

// 🔧 создание и настройка порта
func New(port string) (*UART, error) {
	u := &UART{port: port}

	cmd := exec.Command("bash", "-c",
		"stty -F "+port+" 115200 cs8 parenb cmspar -crtscts raw -echo min 0 time 10")
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("stty error: %w", err)
	}

	f, err := os.OpenFile(port, os.O_RDWR, 0666)
	if err != nil {
		return nil, err
	}

	u.file = f
	return u, nil
}

// 📥 фоновое чтение
func (u *UART) StartReader() {
	go func() {
		buf := make([]byte, 256)

		for {
			n, err := u.file.Read(buf)
			if err != nil {
				continue
			}

			for i := 0; i < n; i++ {
				b := buf[i]

				fmt.Printf("[%02X] %02X ", u.currentAddress, b)

				// 📌 получили 0x35 → отправляем команду 9
				if b == 0x35 && !u.sent {
					u.sent = true
					u.waitingStatus = true

					fmt.Printf("\n[%02X] → sending 09\n", u.currentAddress)

					err := u.SendSpace(0x09)
					if err != nil {
						fmt.Println("send error:", err)
					}

					continue
				}

				// 📌 получили статус
				if u.waitingStatus {
					u.waitingStatus = false

					u.responseCount++

					fmt.Printf("\n[%02X] → parsing status\n", u.currentAddress)
					fmt.Printf("[%02X] BIN: %08b\n", u.currentAddress, b)

					parseStatus(b)
				}
			}
		}
	}()
}

// 📤 отправка (9-й бит = 0)
func (u *UART) SendSpace(b byte) error {
	cmd := exec.Command("bash", "-c",
		"stty -F "+u.port+" parenb cmspar -parodd")
	if err := cmd.Run(); err != nil {
		return err
	}

	_, err := u.file.Write([]byte{b})
	return err
}

// 📤 отправка (9-й бит = 1)
func (u *UART) SendMark(b byte) error {
	cmd := exec.Command("bash", "-c",
		"stty -F "+u.port+" parenb cmspar parodd")
	if err := cmd.Run(); err != nil {
		return err
	}

	_, err := u.file.Write([]byte{b})
	return err
}

// 🔄 сброс состояния протокола
func (u *UART) ResetState() {
	u.sent = false
	u.waitingStatus = false
}

// 📍 установка текущего адреса
func (u *UART) SetCurrentAddress(addr byte) {
	u.currentAddress = addr
}

// 🔚 закрытие порта
func (u *UART) Close() {
	if u.file != nil {
		u.file.Close()
	}
}

// 📊 результат теста скорости
type SpeedResult struct {
	Count int
	AvgMs float64
}

// 🚀 тест скорости опроса
func (u *UART) RunSpeedTest(duration time.Duration) SpeedResult {
	start := time.Now()

	u.responseCount = 0

	addresses := []byte{0xC1, 0xC2}
	index := 0

	for time.Since(start) < duration {
		addr := addresses[index]

		u.ResetState()
		u.SetCurrentAddress(addr)

		err := u.SendSpace(addr)
		if err != nil {
			fmt.Println("send error:", err)
		}

		index = (index + 1) % len(addresses)

		// минимальная пауза (нагрузка на UART)
		time.Sleep(1 * time.Millisecond)
	}

	totalTime := float64(duration.Milliseconds())
	count := u.responseCount

	avg := 0.0
	if count > 0 {
		avg = totalTime / float64(count)
	}

	return SpeedResult{
		Count: count,
		AvgMs: avg,
	}
}

// 📊 разбор статуса
func parseStatus(b byte) {
	fmt.Printf("Status byte: %02X\n", b)

	fmt.Printf("WDT: %v\n", (b>>7)&1 == 1)
	fmt.Printf("Power: %v\n", (b>>6)&1 == 1)
	fmt.Printf("Freq data: %v\n", (b>>5)&1 == 1)
	fmt.Printf("EEPROM write: %v\n", (b>>4)&1 == 1)
	fmt.Printf("Overload: %v\n", (b>>3)&1 == 1)
	fmt.Printf("Mid-wave: %v\n", (b>>2)&1 == 1)
	fmt.Printf("Load data: %v\n", (b>>1)&1 == 1)
	fmt.Printf("Diagnostics: %v\n", b&1 == 1)
	fmt.Println()
}
