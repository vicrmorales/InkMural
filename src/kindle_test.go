package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestConfig(t *testing.T) {
	c, err := lerConfig(strings.NewReader("\xef\xbb\xbf# comentário\r\nMarina = webcal://x.com/a?b=c\r\nMário=https://y\r\nana = <https://z>\r\nMarina = https://w\r\nintervalo = 15\r\nluz=3\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Pessoas) != 3 || len(c.Agendas) != 4 || c.Agendas[0].Origem != "https://x.com/a?b=c" || c.Agendas[3].Pessoa != 0 ||
		c.Agendas[2].Origem != "https://z" || c.Intervalo != 15*time.Minute || c.Luz != 3 || c.Fuso.String() != "America/Sao_Paulo" {
		t.Errorf("%+v", c)
	}
	if c.Pessoas[0].Sigla != "Ma" || c.Pessoas[1].Sigla != "Má" || c.Pessoas[2].Sigla != "A" {
		t.Errorf("siglas %+v", c.Pessoas)
	}
	for _, ruim := range []string{"Ana", "Ana = ", "intervalo = 1", "luz = 99", "fuso = Marte", "Ana = arquivo.ics"} {
		if _, err := lerConfig(strings.NewReader(ruim)); err == nil {
			t.Errorf("aceitou %q", ruim)
		}
	}
}

func TestProximaLeitura(t *testing.T) {
	d := func(h, m int) time.Time { return time.Date(2026, 12, 9, h, m, 0, 0, sp) }
	if p := proximaLeitura(d(10, 0), 30*time.Minute); !p.Equal(d(10, 30)) {
		t.Error(p)
	}
	if p := proximaLeitura(d(23, 50), 30*time.Minute); !p.Equal(d(24, 0).Add(5 * time.Second)) {
		t.Error(p)
	}
}

func TestToque(t *testing.T) {
	var b bytes.Buffer
	ev := func(tipo, cod uint16, val int32) {
		b.Write(make([]byte, unsafe.Sizeof(syscall.Timeval{})))
		binary.Write(&b, binary.LittleEndian, struct {
			T, C uint16
			V    int32
		}{tipo, cod, val})
	}
	ev(evAbs, absMTI, 1) // toque completo à direita, avisado pelos dois caminhos
	ev(evKey, btnTouch, 1)
	ev(evAbs, absMTX, 900)
	ev(0, 0, 0)
	ev(evAbs, absMTI, -1)
	ev(evKey, btnTouch, 0)
	ev(evKey, btnTouch, 1) // modelo que só usa BTN_TOUCH, à esquerda
	ev(evAbs, absMTX, 100)
	ev(evKey, btnTouch, 0)
	c := make(chan gesto, 9)
	(&painel{}).lerToque(&b, 1000, 1000, c)
	if len(c) != 2 || <-c != toqueDireita || <-c != toqueEsquerda {
		t.Error("gestos errados")
	}
	if !(&painel{espelho: true}).ladoDireito(100, 0, 1000, 1000) || !(&painel{troca: true}).ladoDireito(0, 900, 1000, 1000) {
		t.Error("orientação do sensor ignorada")
	}
}

func TestDespertador(t *testing.T) {
	dirRTC = t.TempDir()
	if armarDespertador(time.Hour) {
		t.Error("sem relógio não pode dizer que armou")
	}
	r := filepath.Join(dirRTC, "rtc1")
	os.MkdirAll(r, 0o755)
	os.WriteFile(filepath.Join(r, "since_epoch"), []byte("1000\n"), 0o644)
	if !armarDespertador(time.Hour) {
		t.Error("não armou")
	}
	if b, _ := os.ReadFile(filepath.Join(r, "wakealarm")); string(b) != "4600" {
		t.Errorf("alarme %s", b)
	}
}

func TestFalhaUsaCopiaESemVazarLink(t *testing.T) {
	resposta := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:" + time.Now().UTC().Format("20060102T150405Z") + "\nSUMMARY:Oi\nEND:VEVENT\nEND:VCALENDAR\n"
	codigo := 200
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(codigo)
		w.Write([]byte(resposta))
	}))
	var saida bytes.Buffer
	log.SetOutput(&saida)
	defer log.SetOutput(os.Stderr)
	c := &casa{cache: t.TempDir(), cfg: &Config{Fuso: sp, Pessoas: []Pessoa{{"Ana", "A"}}, Agendas: []Agenda{{0, s.URL + "/segredo.ics"}}}}

	passo := func(nome string, eventos int, aviso string) {
		t.Helper()
		c.atualizar()
		if len(c.evs) != eventos || !strings.HasPrefix(c.aviso, aviso) || (aviso == "") != (c.aviso == "") {
			t.Errorf("%s: %d eventos, aviso %q", nome, len(c.evs), c.aviso)
		}
	}
	passo("normal", 1, "")
	codigo = 404
	passo("link recusado", 1, "Ana parou em ")
	codigo, resposta = 200, "<html>login</html>"
	passo("página no lugar da agenda", 1, "Ana parou em ")
	resposta = "BEGIN:VCALENDAR\nBEGIN:VEVENT\n"
	passo("arquivo pela metade", 1, "Ana parou em ")
	s.Close()
	passo("sem rede", 1, "Ana parou em ")
	c.cache = t.TempDir()
	passo("sem rede e sem cópia", 0, "Ana: sem conexão")
	if strings.Contains(saida.String(), "segredo") {
		t.Error("o link secreto foi para o log:\n" + saida.String())
	}
}

func TestCertificadoDesconhecidoRecusado(t *testing.T) {
	s := httptest.NewTLSServer(http.NotFoundHandler())
	defer s.Close()
	s.Config.ErrorLog = log.New(bytes.NewBuffer(nil), "", 0)
	if _, err := cliente.Get(s.URL); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Error(err)
	}
}

// Uma noite inteira na bateria com um Kindle de mentira: dorme entre leituras, vira o dia à meia-noite,
// aceita toque depois do botão, e sai quando seguram a tela.
func TestNoiteNaBateria(t *testing.T) {
	dir := t.TempDir()
	programa := func(nome, corpo string) {
		os.WriteFile(filepath.Join(dir, nome), []byte("#!/bin/sh\n"+corpo), 0o755)
	}
	programa("fbink", `echo "fbink $*" >>`+dir+`/chamadas`)
	programa("lipc-set-prop", `echo "$*" >>`+dir+`/chamadas`)
	programa("lipc-get-prop", `case $2 in isCharging) echo 0;; battLevel) echo 55;; esac`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	dirRTC, arqTela = filepath.Join(dir, "rtc"), filepath.Join(dir, "tela.png")
	rtc := filepath.Join(dirRTC, "rtc0")
	os.MkdirAll(rtc, 0o755)
	os.WriteFile(filepath.Join(rtc, "since_epoch"), []byte("1000"), 0o644)

	var leituras []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Date", agora().UTC().Format(http.TimeFormat))
		if r.Method == "GET" {
			leituras = append(leituras, agora().In(sp).Format("15:04"))
			w.Write([]byte("BEGIN:VCALENDAR\n"))
			for d := 1; d <= 9; d++ {
				w.Write([]byte("BEGIN:VEVENT\nDTSTART:2026121" + string(rune('0'+d)) + "T120000Z\nSUMMARY:A\nEND:VEVENT\n"))
			}
			w.Write([]byte("END:VCALENDAR\n"))
		}
	}))
	defer s.Close()
	antes, rede := ajuste, enderecoHora
	defer func() {
		ajuste, enderecoHora = antes, rede
		dormir, depois = time.Sleep, time.After
	}()
	enderecoHora = s.URL
	ajuste = time.Until(time.Date(2026, 12, 9, 22, 50, 0, 0, sp))

	gestos := make(chan gesto, 1)
	dormir = func(d time.Duration) { ajuste += d }
	acoes := []gesto{toqueDireita, toqueEsquerda, segurou}
	tocando := false
	depois = func(d time.Duration) <-chan time.Time {
		c := make(chan time.Time, 1)
		if tocando && len(acoes) > 0 {
			gestos <- acoes[0]
			acoes = acoes[1:]
			return c
		}
		ajuste += d
		c <- time.Time{}
		return c
	}
	sonos := 0
	suspender = func() error {
		sonos++
		b, _ := os.ReadFile(filepath.Join(rtc, "wakealarm"))
		n, _ := time.ParseDuration(string(b) + "s")
		if sonos == 6 { // aperta o botão um minuto depois de dormir
			tocando = true
			n = 1060 * time.Second
		}
		ajuste += n - 1000*time.Second
		return nil
	}

	c := &casa{cache: dir, cfg: &Config{Fuso: sp, Intervalo: 30 * time.Minute, Pessoas: []Pessoa{{"Ana", "A"}}, Agendas: []Agenda{{0, s.URL}}}}
	fim := make(chan bool)
	go func() { rodar(c, &painel{w: 1072, h: 1448}, gestos); close(fim) }()
	select {
	case <-fim:
	case <-time.After(30 * time.Second):
		t.Fatal("não saiu")
	}
	if l := strings.Join(leituras, " "); l != "22:50 23:20 23:50 00:00 00:30 01:00" {
		t.Error("leituras: ", l)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "chamadas"))
	// Pisca ao abrir, na virada do dia, ao avançar e ao voltar. As outras leituras só mudam a hora do rodapé.
	if n := strings.Count(string(b), "fbink -f"); n != 4 {
		t.Errorf("piscou %d vezes\n%s", n, b)
	}
	if n := strings.Count(string(b), "fbink -q"); n != 4 {
		t.Errorf("%d atualizações sem piscar\n%s", n, b)
	}
}
