package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Pontos de contato com o aparelho. São variáveis só para o teste simular o Kindle.
var (
	dirRTC  = "/sys/class/rtc"
	arqTela = "/var/tmp/calendario.png"
	fbink   = "fbink"
	dormir  = time.Sleep
	depois  = time.After
	// suspender só volta quando o Kindle acorda.
	suspender = func() error { return os.WriteFile("/sys/power/state", []byte("mem"), 0o644) }
)

func lipcLer(servico, prop string) string {
	b, err := exec.Command("lipc-get-prop", servico, prop).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func lipcGravar(servico, prop string, v int) {
	if b, err := exec.Command("lipc-set-prop", "-i", servico, prop, strconv.Itoa(v)).CombinedOutput(); err != nil {
		log.Printf("lipc %s %s=%d: %v %s", servico, prop, v, err, b)
	}
}

func bateria() int {
	n, err := strconv.Atoi(lipcLer("com.lab126.powerd", "battLevel"))
	if err != nil {
		return -1
	}
	return n
}

// naTomada só responde não quando o Kindle afirma que está na bateria: na dúvida, não dorme.
func naTomada() bool { return lipcLer("com.lab126.powerd", "isCharging") != "0" }

func manterAcordado() { lipcGravar("com.lab126.powerd", "preventScreenSaver", 1) }

type painel struct {
	w, h           int
	troca, espelho bool // como o sensor de toque está montado
	ultima         []byte
}

// abrirPainel pergunta ao FBInk o tamanho da tela e como o toque está montado neste modelo.
func abrirPainel() (*painel, error) {
	b, err := exec.Command(fbink, "-e").Output()
	if err != nil {
		return nil, fmt.Errorf("fbink -e: %v", err)
	}
	v := map[string]string{}
	for _, par := range strings.Split(string(b), ";") {
		k, x, _ := strings.Cut(strings.TrimSpace(par), "=")
		v[k] = strings.Trim(x, "'")
	}
	p := &painel{troca: v["touchSwapAxes"] == "1", espelho: v["touchMirrorX"] == "1"}
	p.w, _ = strconv.Atoi(v["viewWidth"])
	p.h, _ = strconv.Atoi(v["viewHeight"])
	log.Print(Tf("aparelho %s (%s), tela %dx%d, FBInk %s", v["deviceName"], v["deviceCodename"], p.w, p.h, v["FBINK_VERSION"]))
	if p.w == 0 || p.h == 0 {
		return nil, errors.New(T("o FBInk não informou o tamanho da tela"))
	}
	return p, nil
}

// mostrar só pisca a tela quando a agenda muda. Se mudou apenas o rodapé, atualiza sem piscar.
func (p *painel) mostrar(t tela, rodape int) {
	if string(p.ultima) == string(t.Pix) {
		return
	}
	corpo := rodape * t.Stride
	pisca := len(p.ultima) != len(t.Pix) || string(p.ultima[:corpo]) != string(t.Pix[:corpo])
	if err := gravarPNG(arqTela, t); err != nil {
		log.Print(Tf("gravar imagem: %v", err))
		return
	}
	args := []string{"-q", "-g", "file=" + arqTela}
	if pisca {
		args = append([]string{"-f"}, args...)
	}
	if b, err := exec.Command(fbink, args...).CombinedOutput(); err != nil {
		log.Printf("fbink: %v %s", err, b)
		return
	}
	p.ultima = append(p.ultima[:0], t.Pix...)
}

// ---- toque ----

type gesto int

const (
	toqueEsquerda gesto = iota
	toqueDireita
	segurou
)

const (
	evKey, evAbs           = 1, 3
	btnTouch               = 0x14a
	absMTX, absMTY, absMTI = 0x35, 0x36, 0x39
)

// lerToque traduz os eventos do kernel em gestos. Lado direito avança, esquerdo volta, 3 s segura.
func (p *painel) lerToque(r io.Reader, maxX, maxY int, c chan<- gesto) error {
	tamEvento := int(unsafe.Sizeof(syscall.Timeval{})) + 8
	buf := make([]byte, tamEvento)
	var x, y int
	var desde time.Time
	for {
		if _, err := io.ReadFull(r, buf); err != nil {
			return err
		}
		e := buf[tamEvento-8:]
		tipo, cod := binary.LittleEndian.Uint16(e), binary.LittleEndian.Uint16(e[2:])
		val := int32(binary.LittleEndian.Uint32(e[4:]))
		desceu, subiu := false, false
		switch {
		case tipo == evAbs && cod == absMTX:
			x = int(val)
		case tipo == evAbs && cod == absMTY:
			y = int(val)
		case tipo == evAbs && cod == absMTI:
			desceu, subiu = val >= 0, val < 0
		case tipo == evKey && cod == btnTouch: // há modelo que só avisa por aqui que o dedo saiu
			desceu, subiu = val != 0, val == 0
		}
		if desceu && desde.IsZero() {
			desde = time.Now()
		}
		if !subiu || desde.IsZero() {
			continue
		}
		g := toqueEsquerda
		if time.Since(desde) >= 3*time.Second {
			g = segurou
		} else if p.ladoDireito(x, y, maxX, maxY) {
			g = toqueDireita
		}
		desde = time.Time{}
		select {
		case c <- g:
		default: // tela ocupada desenhando: ignora toques a mais
		}
	}
}

func (p *painel) ladoDireito(x, y, maxX, maxY int) bool {
	if p.troca {
		x, maxX = y, maxY
	}
	if p.espelho {
		x = maxX - x
	}
	return x > maxX/2
}

// ---- sono ----

// armarDespertador programa todos os relógios do aparelho, porque muda por modelo qual deles acorda.
// Cada alarme é relativo à hora do próprio relógio, que pode não ser a hora certa.
func armarDespertador(daqui time.Duration) bool {
	ok := false
	rtcs, _ := filepath.Glob(filepath.Join(dirRTC, "rtc*"))
	for _, r := range rtcs {
		b, err := os.ReadFile(filepath.Join(r, "since_epoch"))
		if err != nil {
			continue
		}
		agora, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		if err != nil {
			continue
		}
		alarme := filepath.Join(r, "wakealarm")
		quer := strconv.FormatInt(agora+int64(daqui/time.Second), 10)
		os.WriteFile(alarme, []byte("0"), 0o644)
		err = os.WriteFile(alarme, []byte(quer), 0o644)
		lido, _ := os.ReadFile(alarme)
		if err == nil && strings.TrimSpace(string(lido)) == quer {
			ok = true
		}
	}
	return ok
}

// dormirAte suspende o Kindle até a hora marcada ou até apertarem o botão. Devolve false se não conseguiu.
func dormirAte(quando time.Time) bool {
	// O Wi-Fi ligado impede a suspensão e leva alguns segundos para soltar.
	lipcGravar("com.lab126.cmd", "wirelessEnable", 0)
	defer func() {
		lipcGravar("com.lab126.powerd", "wakeUp", 1)
		manterAcordado()
	}()
	for i := 0; i < 3; i++ {
		dormir(5 * time.Second)
		falta := quando.Sub(agora())
		if falta < 10*time.Second {
			return true
		}
		// Sem despertador o Kindle não acordaria mais sozinho, então não suspende.
		if !armarDespertador(falta) {
			log.Print(T("nenhum relógio aceitou o despertador"))
			return false
		}
		err := suspender()
		if err == nil {
			return true
		}
		log.Print(Tf("suspender: %v", err))
	}
	return false
}
