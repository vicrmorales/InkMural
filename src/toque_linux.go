package main

import (
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func ioctlLer(f *os.File, num, tam uintptr, p unsafe.Pointer) bool {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), 2<<30|tam<<16|'E'<<8|num, uintptr(p))
	return e == 0
}

// ouvirToque acha a tela de toque entre os dispositivos de entrada, já que o número muda por modelo.
func (p *painel) ouvirToque(c chan<- gesto) {
	achou := false
	arqs, _ := filepath.Glob("/dev/input/event*")
	for _, a := range arqs {
		f, err := os.Open(a)
		if err != nil {
			continue
		}
		var bits [8]byte
		var eixoX, eixoY [6]int32 // struct input_absinfo: valor, mínimo, máximo...
		if !ioctlLer(f, 0x20+evAbs, 8, unsafe.Pointer(&bits)) || bits[absMTX/8]&(1<<(absMTX%8)) == 0 ||
			!ioctlLer(f, 0x40+absMTX, 24, unsafe.Pointer(&eixoX)) || !ioctlLer(f, 0x40+absMTY, 24, unsafe.Pointer(&eixoY)) {
			f.Close()
			continue
		}
		log.Print(Tf("toque em %s, máximo %dx%d", a, eixoX[2], eixoY[2]))
		achou = true
		go func() {
			log.Print(Tf("toque parou: %v", p.lerToque(f, int(eixoX[2]), int(eixoY[2]), c)))
		}()
	}
	if !achou {
		log.Print(T("tela de toque não encontrada"))
	}
}
