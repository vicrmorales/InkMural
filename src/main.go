// Calendário da casa: junta as agendas iCal da família e desenha direto na tela do Kindle.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const diasAFrente = 90

//go:embed cacert.pem
var certificados []byte // o Kindle antigo não conhece as autoridades atuais

type Pessoa struct{ Nome, Sigla string }

type Agenda struct {
	Pessoa int
	Origem string // link iCal, ou o endereço da agenda no Google (para a principal, o e-mail da pessoa)
}

func (a Agenda) google() bool { return !strings.Contains(a.Origem, "://") }

type Config struct {
	Pessoas   []Pessoa
	Agendas   []Agenda
	Fuso      *time.Location
	Intervalo time.Duration
	Luz       int
}

// lerConfig lê o agendas.txt. As chaves valem em português e em inglês (idioma ou language, fuso ou timezone...).
func lerConfig(r io.Reader) (*Config, error) {
	c := &Config{Intervalo: 30 * time.Minute}
	fuso := "America/Sao_Paulo"
	var linhas []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		linhas = append(linhas, strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\xef\xbb\xbf")))
	}
	// O idioma vem antes de tudo, para os erros já saírem nele.
	idiomaRuim := ""
	for _, l := range linhas {
		k, v, _ := strings.Cut(l, "=")
		if k = strings.ToLower(strings.TrimSpace(k)); k == "idioma" || k == "language" {
			if v = strings.TrimSpace(v); !definirIdioma(v) {
				idiomaRuim = v
			}
		}
	}
	if idiomaRuim != "" {
		return nil, fmt.Errorf("%s", Tf("agendas.txt: o idioma \"%s\" não existe (use pt, en, es ou zh)", idiomaRuim))
	}
	for n, l := range linhas {
		n++
		if l == "" || l[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		k, v = strings.TrimSpace(k), strings.Trim(v, " \t<>\"")
		if !ok || k == "" || v == "" {
			return nil, fmt.Errorf("%s", Tf("agendas.txt, linha %d: use Nome = e-mail ou link", n))
		}
		numero, errNum := strconv.Atoi(v)
		switch chave := strings.ToLower(k); {
		case strings.Contains(v, "://") || strings.Contains(v, "@"):
			if resto, ok := strings.CutPrefix(v, "webcal://"); ok {
				v = "https://" + resto
			} else if !strings.Contains(v, "://") {
				v = strings.ToLower(v)
			}
			i := 0
			for i < len(c.Pessoas) && !strings.EqualFold(c.Pessoas[i].Nome, k) {
				i++
			}
			if i == len(c.Pessoas) {
				c.Pessoas = append(c.Pessoas, Pessoa{Nome: k})
			}
			c.Agendas = append(c.Agendas, Agenda{i, v})
		case chave == "idioma" || chave == "language":
		case chave == "fuso" || chave == "timezone" || chave == "zona":
			fuso = v
		case (chave == "intervalo" || chave == "interval") && errNum == nil && numero >= 5:
			c.Intervalo = time.Duration(numero) * time.Minute
		case (chave == "luz" || chave == "light") && errNum == nil && numero >= 0 && numero <= 24:
			c.Luz = numero
		default:
			return nil, fmt.Errorf("%s", Tf("agendas.txt, linha %d: não entendi \"%s\"", n, k))
		}
	}
	// Aceita também o nome que o Windows dá ao fuso, que o assistente de instalação copia.
	var err error
	if c.Fuso, err = time.LoadLocation(fuso); err != nil {
		nome, ok := fusosWindows[strings.TrimSuffix(fuso, "_dstoff")]
		if c.Fuso, err = time.LoadLocation(nome); !ok || err != nil {
			return nil, fmt.Errorf("%s", Tf("agendas.txt: o fuso \"%s\" não existe", fuso))
		}
	}
	c.siglas()
	return c, sc.Err()
}

// siglas usa a inicial, e duas letras quando a inicial se repete.
func (c *Config) siglas() {
	conta := map[string]int{}
	ini := func(s string, n int) string { r := []rune(s); return string(r[:min(n, len(r))]) }
	for _, p := range c.Pessoas {
		conta[strings.ToUpper(ini(p.Nome, 1))]++
	}
	for i, p := range c.Pessoas {
		s := strings.ToUpper(ini(p.Nome, 1))
		if r := []rune(p.Nome); conta[s] > 1 && ehCJK(r[0]) { // 王芳 e 王伟: dois ideogramas não cabem no selo
			s = string(r[len(r)-1])
		} else if conta[s] > 1 {
			s += strings.ToLower(strings.TrimPrefix(ini(p.Nome, 2), ini(p.Nome, 1)))
		}
		c.Pessoas[i].Sigla = s
	}
}

// ---- hora certa ----

var ajuste time.Duration

// agora corrige o relógio do Kindle pela hora da internet. Round(0) descarta o relógio
// monotônico do Go, que não anda enquanto o aparelho está suspenso.
func agora() time.Time { return time.Now().Round(0).Add(ajuste) }

var (
	enderecoHora = "http://connectivitycheck.gstatic.com/generate_204"
	esperaRede   = 90 * time.Second
)

// ligarRede espera o Wi-Fi responder e aproveita a resposta para acertar a hora,
// sem a qual os certificados dos sites seriam recusados.
func ligarRede() {
	lipcGravar("com.lab126.cmd", "wirelessEnable", 1)
	lipcGravar("com.lab126.wifid", "enable", 1)
	cli := http.Client{Timeout: 5 * time.Second}
	for ini := time.Now(); time.Since(ini) < esperaRede; time.Sleep(2 * time.Second) {
		r, err := cli.Head(enderecoHora)
		if err != nil {
			continue
		}
		r.Body.Close()
		if d, err := http.ParseTime(r.Header.Get("Date")); err == nil {
			if dif := d.Sub(agora()); dif.Abs() > 30*time.Second {
				ajuste += dif
				log.Print(Tf("relógio corrigido em %s", dif.Round(time.Second)))
			}
		}
		return
	}
	log.Print(T("sem resposta da rede"))
}

// ---- download ----

var cliente = func() *http.Client {
	var raizes *x509.CertPool // no computador valem os certificados do próprio sistema
	if runtime.GOOS == "linux" {
		raizes = x509.NewCertPool()
		raizes.AppendCertsFromPEM(certificados)
	}
	return &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{RootCAs: raizes, Time: agora},
		},
	}
}()

// pedir faz a chamada e lê a resposta. Os erros de rede trazem o endereço da agenda,
// que pode ser secreto, então só o motivo vai para o log.
func pedir(req *http.Request) (codigo int, corpo []byte, err error) {
	r, err := cliente.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			log.Print(Tf("download: %v", u.Err))
		}
		return 0, nil, errors.New(T("sem conexão"))
	}
	defer r.Body.Close()
	if corpo, err = io.ReadAll(io.LimitReader(r.Body, 40<<20)); err != nil {
		return 0, nil, errors.New(T("download interrompido"))
	}
	return r.StatusCode, corpo, nil
}

func baixarICS(link string) ([]byte, error) {
	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		return nil, errors.New(T("link inválido"))
	}
	codigo, b, err := pedir(req)
	if err != nil {
		return nil, err
	}
	if codigo != 200 {
		return nil, errors.New(Tf("link recusado (%d)", codigo))
	}
	if !bytes.Contains(b[:min(len(b), 200)], []byte("BEGIN:VCALENDAR")) || !bytes.Contains(b[max(0, len(b)-200):], []byte("END:VCALENDAR")) {
		return nil, errors.New(T("o link não é iCal"))
	}
	return b, nil
}

type casa struct {
	cfg    *Config
	google *contaGoogle // nil se ninguém usa
	cache  string
	evs    []Evento
	aviso  string // problema a mostrar no rodapé
	falhou bool
	lidoEm time.Time
}

// atualizar baixa tudo. Agenda que falhar continua com a última cópia boa, e o rodapé avisa.
func (c *casa) atualizar() {
	c.aviso, c.falhou, c.lidoEm = "", false, agora().In(c.cfg.Fuso)
	hoje := meiaNoite(c.lidoEm)
	de, ate := hoje.AddDate(0, 0, -31), hoje.AddDate(0, 0, diasAFrente+1)
	var todos []Evento
	for _, a := range c.cfg.Agendas {
		nome := c.cfg.Pessoas[a.Pessoa].Nome
		arq := filepath.Join(c.cache, fmt.Sprintf("%x", sha256.Sum256([]byte(a.Origem)))[:16])
		var b []byte
		var err error
		if a.google() {
			b, err = c.google.baixar(a.Origem, de, ate)
		} else {
			b, err = baixarICS(a.Origem)
		}
		if err == nil {
			if e := gravar(arq, b); e != nil {
				log.Print(Tf("cache: %v", e))
			}
		} else {
			c.falhou = true
			log.Printf("%s: %v", nome, err)
			msg := fmt.Sprintf("%s: %v", nome, err)
			if info, e := os.Stat(arq); e == nil {
				b, _ = os.ReadFile(arq)
				quando := info.ModTime().In(c.cfg.Fuso)
				msg = Tf("%s parou em %s", nome, diaCurto(quando)+" "+quando.Format("15:04"))
			}
			if c.aviso == "" {
				c.aviso = msg
			}
		}
		var evs []Evento
		var avisos []string
		if !a.google() {
			evs, avisos = lerICS(b, de, ate, c.cfg.Fuso)
		} else if b != nil {
			evs, avisos = lerGoogle(b, c.cfg.Fuso)
		}
		for _, s := range avisos {
			log.Printf("%s: %s", nome, s)
		}
		for i := range evs {
			evs[i].Quem = []int{a.Pessoa}
		}
		if err == nil {
			log.Print(Tf("%s: ok, compromissos: %d", nome, len(evs)))
		}
		todos = append(todos, evs...)
	}
	c.evs = juntar(todos)
	if b := bateria(); b >= 0 {
		log.Print(Tf("bateria %d%%", b))
	}
}

func (c *casa) status() string {
	s := c.aviso
	if s == "" {
		s = Tf("atualizado %s", c.lidoEm.Format("15:04"))
	}
	if b := bateria(); b >= 0 && b < 20 {
		s = Tf("bateria %d%% • %s", b, s)
	}
	return s
}

// gravar troca o arquivo de uma vez, para uma queda de energia não deixar meia agenda.
func gravar(arq string, b []byte) error {
	if err := os.WriteFile(arq+".tmp", b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(arq+".tmp", arq); err != nil {
		return err
	}
	return os.Chtimes(arq, agora(), agora())
}

func gravarPNG(arq string, t tela) error {
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&b, t.Gray); err != nil {
		return err
	}
	return os.WriteFile(arq, b.Bytes(), 0o644)
}

// ---- laço principal ----

// proximaLeitura respeita o intervalo, mas nunca passa da meia-noite com o dia errado na tela.
func proximaLeitura(ultima time.Time, intervalo time.Duration) time.Time {
	p := ultima.Add(intervalo)
	if virada := meiaNoite(ultima).AddDate(0, 0, 1).Add(5 * time.Second); p.After(virada) {
		return virada
	}
	return p
}

func rodar(c *casa, p *painel, gestos <-chan gesto) {
	paginas := []time.Time{} // vazio = hoje
	var proximo time.Time
	desenha := func() {
		h := agora().In(c.cfg.Fuso)
		foco, st := meiaNoite(h), c.status()
		if n := len(paginas); n > 0 {
			foco, st = paginas[n-1], T("toque à esquerda para voltar")
		}
		var t tela
		var rodape int
		t, proximo, rodape = desenhar(c.cfg, c.evs, foco, h, p.w, p.h, st)
		p.mostrar(t, rodape)
	}
	acordadoAte := agora().Add(time.Minute) // na bateria, tempo para usar o toque antes de dormir
	for {
		ligarRede()
		c.atualizar()
		paginas = nil
		desenha()
		espera := c.cfg.Intervalo
		if c.falhou && naTomada() {
			espera = min(espera, 5*time.Minute)
		}
		prazo := proximaLeitura(c.lidoEm, espera)

		for agora().Before(prazo) {
			if !naTomada() && agora().After(acordadoAte) {
				if !dormirAte(prazo) {
					acordadoAte = agora().Add(5 * time.Minute) // tenta de novo depois
				} else if prazo.Sub(agora()) > 10*time.Second { // acordou antes: alguém apertou o botão
					acordadoAte = agora().Add(time.Minute)
				}
				continue
			}
			// Olha de minuto em minuto se tiraram da tomada.
			select {
			case g := <-gestos:
				acordadoAte = agora().Add(time.Minute)
				switch {
				case g == segurou:
					return
				case g == toqueDireita && !proximo.IsZero():
					paginas = append(paginas, proximo)
				case g == toqueEsquerda && len(paginas) > 0:
					paginas = paginas[:len(paginas)-1]
				default:
					continue
				}
				desenha()
			case <-depois(min(time.Minute, max(time.Second, prazo.Sub(agora())))):
				if len(paginas) > 0 && agora().After(acordadoAte) { // ninguém mexendo: volta para hoje
					paginas = nil
					desenha()
				}
			}
		}
	}
}

func main() {
	pasta := flag.String("pasta", "/mnt/us/calendario", "pasta com agendas.txt")
	imagem := flag.String("imagem", "", "no computador: testa as agendas, grava a tela neste PNG e sai com 1 se algo falhar")
	tamanho := flag.String("tela", "1236x1648", "tamanho usado com -imagem")
	flag.StringVar(&fbink, "fbink", fbink, "programa que escreve na tela")
	flag.Parse()

	p := &painel{}
	var err error
	if *imagem != "" {
		log.SetOutput(os.Stdout)
		log.SetFlags(0)
		_, err = fmt.Sscanf(*tamanho, "%dx%d", &p.w, &p.h)
	} else {
		p, err = abrirPainel()
	}
	if err != nil {
		log.Fatal(err)
	}

	// A configuração vem antes das fontes, para os erros já saírem no idioma escolhido.
	f, err := os.Open(filepath.Join(*pasta, "agendas.txt"))
	var cfg *Config
	if err == nil {
		cfg, err = lerConfig(f)
		f.Close()
	} else {
		err = errors.New(T("falta o arquivo agendas.txt"))
	}
	if e := carregarFontes(p.w); e != nil {
		log.Fatal(e)
	}

	mostrar := func(t tela, rodape int) {
		if *imagem != "" {
			if err := gravarPNG(*imagem, t); err != nil {
				log.Fatal(err)
			}
			return
		}
		p.mostrar(t, rodape)
	}

	if err == nil && len(cfg.Agendas) == 0 {
		err = errors.New(T("nenhuma agenda cadastrada no arquivo agendas.txt"))
	}
	var google *contaGoogle
	for i := 0; err == nil && google == nil && i < len(cfg.Agendas); i++ {
		if cfg.Agendas[i].google() {
			google, err = abrirGoogle(*pasta)
		}
	}
	if err != nil {
		log.Print(err)
		mostrar(telaAviso(p.w, p.h, T("Falta configurar"), Tf("Motivo: %s.", limpar(err.Error())),
			T("Corrija pelo computador e abra de novo. O Kindle volta ao normal em 1 minuto.")), p.h)
		if *imagem != "" {
			os.Exit(1)
		}
		time.Sleep(time.Minute)
		return
	}

	c := &casa{cfg: cfg, google: google, cache: filepath.Join(*pasta, "cache")}
	if *imagem != "" { // sem cópias antigas, para o teste mostrar a situação de agora
		if c.cache, err = os.MkdirTemp("", "calendario"); err != nil {
			log.Fatal(err)
		}
		defer os.RemoveAll(c.cache)
	}
	if err := os.MkdirAll(c.cache, 0o755); err != nil {
		log.Print(err)
	}
	if *imagem != "" {
		c.atualizar()
		h := agora().In(cfg.Fuso)
		t, _, rodape := desenhar(cfg, c.evs, meiaNoite(h), h, p.w, p.h, c.status())
		mostrar(t, rodape)
		if c.falhou {
			os.RemoveAll(c.cache)
			os.Exit(1)
		}
		return
	}

	manterAcordado()
	luz, errLuz := strconv.Atoi(lipcLer("com.lab126.powerd", "flIntensity"))
	lipcGravar("com.lab126.powerd", "flIntensity", cfg.Luz)
	gestos := make(chan gesto, 1)
	p.ouvirToque(gestos)
	mostrar(telaAviso(p.w, p.h, T("Buscando as agendas"), T("Toque à direita para ver mais dias e à esquerda para voltar."),
		T("Para sair, segure o dedo na tela por 3 segundos e solte.")), p.h)
	rodar(c, p, gestos)
	if errLuz == nil {
		lipcGravar("com.lab126.powerd", "flIntensity", luz)
	}
}
