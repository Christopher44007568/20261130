package main

import (
	"syscall"
	"unsafe"
)

// 仅使用标准库 syscall 实现终端原始模式与尺寸探测（Linux）。

const (
	tcgets     = 0x5401
	tcsets     = 0x5402
	tiocgwinsz = 0x5413
)

type winsize struct {
	row, col, xpix, ypix uint16
}

func termSize(fd int) (w, h int) {
	var ws winsize
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tiocgwinsz, uintptr(unsafe.Pointer(&ws)))
	return int(ws.col), int(ws.row)
}

// makeRaw 切换终端为原始模式（无回显、非规范输入、非阻塞读），
// 返回恢复函数。
func makeRaw(fd int) (func(), error) {
	var old syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tcgets, uintptr(unsafe.Pointer(&old))); e != 0 {
		return nil, e
	}
	raw := old
	raw.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG
	raw.Cc[syscall.VMIN] = 0
	raw.Cc[syscall.VTIME] = 0
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tcsets, uintptr(unsafe.Pointer(&raw))); e != 0 {
		return nil, e
	}
	return func() {
		syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tcsets, uintptr(unsafe.Pointer(&old)))
	}, nil
}

// readKeys 非阻塞读取当前可用的按键，解析方向键转义序列。
// 返回规范化按键：'w”a”s”d' 方向、'+”-”z”x”r”q' 等。
func readKeys(fd int) []byte {
	buf := make([]byte, 256)
	n, _ := syscall.Read(fd, buf)
	var keys []byte
	for i := 0; i < n; i++ {
		c := buf[i]
		if c == 0x1b && i+2 < n && buf[i+1] == '[' {
			switch buf[i+2] {
			case 'A':
				keys = append(keys, 'w')
			case 'B':
				keys = append(keys, 's')
			case 'C':
				keys = append(keys, 'd')
			case 'D':
				keys = append(keys, 'a')
			}
			i += 2
			continue
		}
		if c == 3 || c == 0x1b { // Ctrl-C / 裸 ESC
			keys = append(keys, 'q')
			continue
		}
		keys = append(keys, c)
	}
	return keys
}
