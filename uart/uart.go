package uart

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

type UART struct {
	port string
	file *os.File
	fd   int

	sent           bool
	waitingStatus  bool
	currentAddress byte

	responseCount int
}

// 🔧 настройка через termios
func New(port string) (*UART, error) {
	f, err := os.OpenFile(port, os.O_RDWR|unix.O_NOCTTY, 0666)
	if err != nil {
		return nil, err
	}

	u := &UART{
		port: port,
		file: f,
		fd:   int(f.Fd()),
	}

	err = u.configure()
	if err != nil {
		return nil, err
	}

	return u, nil
}

func (u *UART) configure() error {
	t, err := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	if err != nil {
		return err
	}

	// 115200
	t.Ispeed = unix.B115200
	t.Ospeed = unix.B115200

	// 8N1 + включаем parity + CMSPAR
	t.Cflag &^= unix.CSIZE
	t.Cflag |= unix.CS8 | unix.CREAD | unix.CLOCAL
	t.Cflag |= unix.PARENB | unix.CMSPAR
	t.Cflag &^= unix.CSTOPB

	// raw mode
	t.Lflag &^= unix.ICANON | unix.ECHO | unix.ECHOE | unix.ISIG
	t.Iflag &^= unix.IXON | unix.IXOFF | unix.ICRNL
	t.Oflag &^= unix.OPOST

	// VMIN / VTIME
	t.Cc[unix.VMIN] = 0
	t.Cc[unix.VTIME] = 10

	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

// 📤 переключение parity

func (u *UART) setMark() error {
	t, _ := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	t.Cflag |= unix.PARODD // MARK
	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

func (u *UART) setSpace() error {
	t, _ := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	t.Cflag &^= unix.PARODD // SPACE
	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

// 📤 отправка

func (u *UART) SendSpace(b byte) error {
	if err := u.setSpace(); err != nil {
		return err
	}
	_, err := u.file.Write([]byte{b})
	return err
}

func (u *UART) SendMark(b byte) error {
	if err := u.setMark(); err != nil {
		return err
	}
	_, err := u.file.Write([]byte{b})
	return err
}

// 📥 чтение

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

				if b == 0x35 && !u.sent {
					u.sent = true
					u.waitingStatus = true

					fmt.Printf("\n[%02X] → sending 09\n", u.currentAddress)
					u.SendSpace(0x09)
					continue
				}

				if u.waitingStatus {
					u.waitingStatus = false
					u.responseCount++

					fmt.Printf("\n[%02X] BIN: %08b\n", u.currentAddress, b)
					parseStatus(b)
				}
			}
		}
	}()
}

// 🔄 state

func (u *UART) ResetState() {
	u.sent = false
	u.waitingStatus = false
}

func (u *UART) SetCurrentAddress(addr byte) {
	u.currentAddress = addr
}

// 🚀 speed test

type SpeedResult struct {
	Count int
	AvgMs float64
}

func (u *UART) RunSpeedTest(duration time.Duration) SpeedResult {
	start := time.Now()

	u.responseCount = 0

	addresses := []byte{0xC1, 0xC2}
	index := 0

	for time.Since(start) < duration {
		addr := addresses[index]

		u.ResetState()
		u.SetCurrentAddress(addr)

		u.SendSpace(addr)

		index = (index + 1) % len(addresses)

		// меньше задержка → быстрее тест
		time.Sleep(200 * time.Microsecond)
	}

	total := float64(duration.Milliseconds())
	count := u.responseCount

	avg := 0.0
	if count > 0 {
		avg = total / float64(count)
	}

	return SpeedResult{
		Count: count,
		AvgMs: avg,
	}
}

// 🔚 close

func (u *UART) Close() {
	if u.file != nil {
		u.file.Close()
	}
}

// 📊 статус

func parseStatus(b byte) {
	fmt.Printf("Status: %02X\n", b)

	fmt.Printf("WDT: %v\n", (b>>7)&1 == 1)
	fmt.Printf("Power: %v\n", (b>>6)&1 == 1)
	fmt.Printf("Freq: %v\n", (b>>5)&1 == 1)
	fmt.Printf("EEPROM: %v\n", (b>>4)&1 == 1)
	fmt.Printf("Overload: %v\n", (b>>3)&1 == 1)
	fmt.Printf("Mid-wave: %v\n", (b>>2)&1 == 1)
	fmt.Printf("Load: %v\n", (b>>1)&1 == 1)
	fmt.Printf("Diag: %v\n\n", b&1 == 1)
}
