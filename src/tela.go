package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed fontes
var fontes embed.FS

const (
	preto  = 0x00
	escuro = 0x55
	cinza  = 0x88
	claro  = 0xC8
	branco = 0xFF
)

type glifo struct {
	X, Y, W, H, Ox, Oy int
	A                  float64
}

type estilo struct {
	Sobe   int // altura das maiúsculas
	Glifos map[rune]glifo
}

// Conjunto de glifos da tela em uso. limpar() também consulta, para saber o que dá para desenhar.
var (
	atlas   *image.Gray
	estilos map[string]estilo
	escala  = 1.0
)

// carregarFontes escolhe o conjunto feito para a largura da tela.
func carregarFontes(largura int) error {
	base := 1072
	for _, l := range []int{1236, 1264} {
		if largura >= l {
			base = l
		}
	}
	if largura < 1072 {
		return fmt.Errorf("%s", Tf("tela de %d px é menor que a de um Paperwhite de 300 ppi", largura))
	}
	b, err := fontes.ReadFile(fmt.Sprintf("fontes/%d.json", base))
	if err != nil {
		return err
	}
	estilos = nil
	if err := json.Unmarshal(b, &estilos); err != nil {
		return err
	}
	if b, err = fontes.ReadFile(fmt.Sprintf("fontes/%d.png", base)); err != nil {
		return err
	}
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return err
	}
	atlas, escala = im.(*image.Gray), float64(base)/1072
	return nil
}

// Ideogramas chineses: um conjunto só, para todas as telas, carregado na primeira vez que aparecem.
var (
	atlasCJK *image.Gray
	cjk      map[string]estilo
	umaVez   sync.Once
)

func carregarCJK() {
	b, err := fontes.ReadFile("fontes/cjk.json")
	if err == nil {
		err = json.Unmarshal(b, &cjk)
	}
	if err == nil {
		b, err = fontes.ReadFile("fontes/cjk.png")
	}
	var im image.Image
	if err == nil {
		im, err = png.Decode(bytes.NewReader(b))
	}
	if g, ok := im.(*image.Gray); err == nil && ok {
		atlasCJK = g
		return
	}
	log.Print("cjk: ", err)
	cjk = nil
}

// Os negritos chineses só têm os caracteres das traduções. Nomes e títulos usam o peso normal.
var reservaCJK = map[string]string{"forte": "texto", "miudoforte": "miudo", "titulo": "texto"}

// glifoDe procura a letra nas fontes da tela e, se for chinesa, no conjunto de ideogramas.
func glifoDe(nome string, r rune) (glifo, *image.Gray, bool) {
	if g, ok := estilos[nome].Glifos[r]; ok {
		return g, atlas, true
	}
	if !ehCJK(r) {
		return glifo{}, nil, false
	}
	umaVez.Do(carregarCJK)
	for _, n := range []string{nome, reservaCJK[nome]} {
		if g, ok := cjk[n].Glifos[r]; ok {
			return g, atlasCJK, true
		}
	}
	return glifo{}, nil, false
}

func temGlifo(r rune) bool { _, _, ok := glifoDe("texto", r); return ok }

// px converte medidas pensadas para a tela de 1072 px.
func px(n float64) int { return int(math.Round(n * escala)) }

type tela struct {
	*image.Gray
	w, h int
}

func novaTela(w, h int) tela {
	t := tela{image.NewGray(image.Rect(0, 0, w, h)), w, h}
	for i := range t.Pix {
		t.Pix[i] = branco
	}
	return t
}

func (t tela) ret(x, y, w, h int, cor uint8) {
	for j := max(0, y); j < min(t.h, y+h); j++ {
		for i := max(0, x); i < min(t.w, x+w); i++ {
			t.SetGray(i, j, color.Gray{Y: cor})
		}
	}
}

func (t tela) misturar(x, y int, cor uint8, a float64) {
	if a <= 0 || x < 0 || y < 0 || x >= t.w || y >= t.h {
		return
	}
	p := &t.Pix[y*t.Stride+x]
	*p = uint8(math.Round(float64(*p) + (float64(cor)-float64(*p))*min(1, a)))
}

func (t tela) disco(cx, cy, r float64, cor uint8) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			t.misturar(x, y, cor, r+0.5-math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy))
		}
	}
}

func largura(nome, s string) int {
	l := 0.0
	for _, r := range s {
		g, _, _ := glifoDe(nome, r)
		l += g.A
	}
	return int(math.Ceil(l))
}

// texto escreve com a linha de base em y e devolve o x final.
func (t tela) texto(nome, s string, x, y int, cor uint8) int {
	px := float64(x)
	for _, r := range s {
		g, img, _ := glifoDe(nome, r)
		for j := 0; j < g.H; j++ {
			for i := 0; i < g.W; i++ {
				if a := img.Pix[(g.Y+j)*img.Stride+g.X+i]; a > 0 {
					t.misturar(int(px+0.5)+g.Ox+i, y+g.Oy+j, cor, float64(a)/255)
				}
			}
		}
		px += g.A
	}
	return int(px + 0.5)
}

func (t tela) direita(nome, s string, x, y int, cor uint8) {
	t.texto(nome, s, x-largura(nome, s), y, cor)
}

func cortar(nome, s string, max int) string {
	if largura(nome, s) <= max {
		return s
	}
	for s != "" && largura(nome, s+"…") > max {
		_, n := utf8.DecodeLastRuneInString(s)
		s = strings.TrimRight(s[:len(s)-n], " ")
	}
	return s + "…"
}

// quebrar divide em até n linhas; a última leva reticências se faltar espaço.
// Quebra nos espaços e, em chinês, entre quaisquer dois ideogramas.
func quebrar(nome, s string, max, n int) []string {
	var linhas []string
	r := []rune(strings.Join(strings.Fields(s), " "))
	for len(r) > 0 {
		if len(linhas) == n-1 || largura(nome, string(r)) <= max {
			return append(linhas, cortar(nome, string(r), max))
		}
		cabe := 1
		for cabe < len(r) && largura(nome, string(r[:cabe+1])) <= max {
			cabe++
		}
		fim := 0
		for j := cabe; j > 0 && fim == 0; j-- {
			if r[j] == ' ' || ehCJK(r[j-1]) || ehCJK(r[j]) {
				fim = j
			}
		}
		if fim == 0 { // palavra maior que a linha: vai cortada, e o resto segue na próxima
			for fim < len(r) && r[fim] != ' ' {
				fim++
			}
		}
		linhas = append(linhas, cortar(nome, string(r[:fim]), max))
		r = []rune(strings.TrimLeft(string(r[fim:]), " "))
	}
	return linhas
}

// selo é a marca de cada pessoa. Sem cor na tela, quem diferencia é a inicial e o preenchimento.
func (t tela) selo(cfg *Config, i int, cx, cy float64) {
	r := float64(px(23))
	fundo, letra := uint8(preto), uint8(branco)
	switch i % 4 {
	case 1:
		t.disco(cx, cy, r, preto)
		t.disco(cx, cy, r-3*escala, branco)
		fundo, letra = branco, preto
	case 2:
		fundo, letra = claro, preto
	case 3:
		fundo, letra = 0x66, branco
	}
	if i%4 != 1 {
		t.disco(cx, cy, r, fundo)
	}
	s := cfg.Pessoas[i].Sigla
	t.texto("miudoforte", s, int(cx)-largura("miudoforte", s)/2, int(cy)+estilos["miudoforte"].Sobe/2, letra)
}

// selos alinha as marcas à direita e devolve onde elas começam.
func (t tela) selos(cfg *Config, quem []int, x, cy int) int {
	passo := px(52)
	for k := len(quem) - 1; k >= 0; k-- {
		t.selo(cfg, quem[k], float64(x-px(23)), float64(cy))
		x -= passo
	}
	return x
}

func meiaNoite(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func toca(e Evento, dia time.Time) bool {
	return e.Inicio.Before(dia.AddDate(0, 0, 1)) && (e.Fim.After(dia) || e.Inicio.Equal(dia))
}

// hora devolve o que vai na coluna de horário de um compromisso visto a partir de um dia.
func hora(e Evento, dia time.Time) (estilo, s string) {
	switch {
	case e.DiaTodo, e.Inicio.Before(dia) && !e.Fim.Before(dia.AddDate(0, 0, 1)):
		return "miudo", T("dia todo")
	case e.Inicio.Before(dia):
		return "miudo", Tf("até %s", e.Fim.Format("15:04"))
	}
	return "forte", e.Inicio.Format("15:04")
}

func ultimoDia(e Evento) time.Time { return meiaNoite(e.Fim.Add(-time.Second)) }

// detalhe é a linha de apoio: quando acaba e onde é.
func detalhe(e Evento, dia time.Time) string {
	var p []string
	if u := ultimoDia(e); u.After(dia) && u.After(meiaNoite(e.Inicio)) && (e.DiaTodo || e.Fim.Sub(e.Inicio) >= 24*time.Hour) {
		p = append(p, Tf("até %s, %s", nomes().curta[u.Weekday()], diaCurto(u)))
	} else if !e.DiaTodo && !e.Inicio.Before(dia) && e.Fim.After(e.Inicio) {
		p = append(p, Tf("até %s", e.Fim.Format("15:04")))
	}
	if e.Local != "" {
		p = append(p, e.Local)
	}
	return strings.Join(p, " • ")
}

func plural(n int) string {
	if n == 1 {
		return T("mais 1 compromisso")
	}
	return Tf("mais %d compromissos", n)
}

// desenhar monta a página que começa em foco. Devolve também o primeiro dia que não coube,
// ou zero se tudo coube, e a altura em que começa o rodapé.
func desenhar(cfg *Config, evs []Evento, foco, agora time.Time, w, h int, status string) (t tela, proximo time.Time, rodape int) {
	t = novaTela(w, h)
	hoje := meiaNoite(agora)
	m := px(56)
	dir := w - m

	// Cabeçalho: folhinha de um lado, mês do outro.
	num := fmt.Sprint(foco.Day())
	base := m + estilos["numero"].Sobe
	x := t.texto("numero", num, m-px(6), base, preto) + px(30)
	t.texto("titulo", nomes().semana[foco.Weekday()], x, m+estilos["titulo"].Sobe, preto)
	t.texto("texto", nomes().meses[foco.Month()-1], x, m+estilos["titulo"].Sobe+px(62), escuro)
	if !foco.Equal(hoje) {
		t.texto("texto", ano(foco), x, m+estilos["titulo"].Sobe+px(118), escuro)
	} else {
		t.texto("forte", T("hoje"), x, base, preto)
	}
	y := max(base, t.mes(evs, foco, hoje, dir, m)) + px(34)
	t.ret(m, y, dir-m, px(6), preto)
	y += px(6)

	// Se nomes e aviso não couberem lado a lado, o rodapé ganha uma segunda linha.
	larguraNomes := 0
	for _, p := range cfg.Pessoas {
		larguraNomes += px(80) + largura("miudo", p.Nome)
	}
	rodape = h - px(96)
	duasLinhas := larguraNomes+largura("miudo", status) > dir-m
	if duasLinhas {
		rodape -= px(46)
	}
	limite := rodape - px(14)

	// Colunas de hora e de dia, largas o bastante para as palavras do idioma em uso.
	larguraHora := max(largura("forte", "00:00"), largura("miudo", T("dia todo")), largura("miudo", Tf("até %s", "00:00"))) + px(20)
	larguraDia := largura("miudoforte", T("amanhã"))
	for i := range 7 {
		larguraDia = max(larguraDia, largura("miudoforte", nomes().curta[i]))
	}
	for _, s := range nomes().mesesCurtos {
		larguraDia = max(larguraDia, largura("dia", "28")+px(8)+largura("miudo", s))
	}
	larguraDia += px(20)

	// Dia em foco, com tudo que estiver acontecendo nele.
	var doDia []Evento
	for _, e := range evs {
		if toca(e, foco) {
			doDia = append(doDia, e)
		}
	}
	y += px(26)
	if len(doDia) == 0 {
		s := T("Nada marcado hoje")
		if !foco.Equal(hoje) {
			s = T("Nada marcado neste dia")
		}
		t.texto("texto", s, m, y+px(36), escuro)
		y += px(62)
	}
	detalhado := len(doDia) <= 5
	colTitulo := m + max(px(140), larguraHora)
	for i, e := range doDia {
		corte := dir - px(52)*len(e.Quem) - px(12) - colTitulo
		linhas, apoio := quebrar("texto", e.Titulo, corte, 1), ""
		if detalhado {
			linhas = quebrar("texto", e.Titulo, corte, 2)
			apoio = cortar("miudo", detalhe(e, foco), corte)
		}
		alt := px(54)*len(linhas) + px(12)
		if apoio != "" {
			alt += px(42)
		}
		// Reserva a linha do "mais N" quando ainda há outros depois deste.
		folga := 0
		if i < len(doDia)-1 {
			folga = px(50)
		}
		if y+alt+folga > limite {
			t.texto("miudoforte", plural(len(doDia)-i), colTitulo, y+px(32), escuro)
			y = limite
			break
		}
		cor, corApoio := uint8(preto), uint8(escuro)
		if !e.DiaTodo && !e.Fim.After(agora) && !e.Inicio.Equal(agora) {
			cor, corApoio = cinza, cinza
		}
		es, s := hora(e, foco)
		t.texto(es, s, m, y+px(38), cor)
		t.selos(cfg, e.Quem, dir, y+px(22))
		for _, l := range linhas {
			t.texto("texto", l, colTitulo, y+px(38), cor)
			y += px(54)
		}
		if apoio != "" {
			t.texto("miudo", apoio, colTitulo, y+px(26), corApoio)
			y += px(42)
		}
		y += px(12)
	}

	// Dias seguintes, pulando os vazios. Cada compromisso entra só no dia em que começa.
	porDia := map[time.Time][]Evento{}
	var ultimo time.Time
	for _, e := range evs {
		if d := meiaNoite(e.Inicio); d.After(foco) {
			porDia[d] = append(porDia[d], e)
			if d.After(ultimo) {
				ultimo = d
			}
		}
	}
	colHora := m + max(px(140), larguraDia)
	colT := colHora + max(px(122), larguraHora)
	y += px(8)
	algum := false
	for d := foco.AddDate(0, 0, 1); !d.After(ultimo); d = d.AddDate(0, 0, 1) {
		lista := porDia[d]
		if len(lista) == 0 {
			continue
		}
		cabem := (limite - y - px(22)) / px(58)
		if cabem < min(2, len(lista)) || limite-y < px(22)+px(100) {
			proximo = d
			break
		}
		algum = true
		t.ret(m, y, dir-m, px(2), cinza)
		y += px(22)
		topo := y
		rotulo := nomes().curta[d.Weekday()]
		if d.Equal(hoje.AddDate(0, 0, 1)) {
			rotulo = T("amanhã")
		}
		t.texto("miudoforte", rotulo, m, y+px(24), preto)
		fim := t.texto("dia", fmt.Sprint(d.Day()), m, y+px(38)+estilos["dia"].Sobe, preto)
		if d.Month() != foco.Month() {
			t.texto("miudo", nomes().mesesCurtos[d.Month()-1], fim+px(8), y+px(38)+estilos["dia"].Sobe, escuro)
		}
		for i, e := range lista {
			if i == cabem-1 && len(lista) > cabem {
				t.texto("miudoforte", plural(len(lista)-i), colHora, y+px(34), escuro)
				y += px(58)
				proximo = d
				break
			}
			es, s := hora(e, d)
			t.texto(es, s, colHora, y+px(38), preto)
			corte := dir - px(52)*len(e.Quem) - px(12) - colT
			titulo := e.Titulo
			if u := ultimoDia(e); e.DiaTodo && u.After(d) {
				sufixo := " " + Tf("até %s", diaCurto(u))
				titulo = cortar("texto", titulo, corte-largura("texto", sufixo)) + sufixo
			}
			t.texto("texto", cortar("texto", titulo, corte), colT, y+px(38), preto)
			t.selos(cfg, e.Quem, dir, y+px(22))
			y += px(58)
		}
		y = max(y, topo+px(100)) + px(8)
		if !proximo.IsZero() {
			break
		}
	}
	if !algum && proximo.IsZero() && foco.Equal(hoje) && y+px(90) < limite {
		t.ret(m, y, dir-m, px(2), cinza)
		t.texto("texto", Tf("Nada marcado nos próximos %d dias", diasAFrente), m, y+px(66), escuro)
	}

	// Rodapé: quem é quem, e se os dados estão em dia.
	t.ret(m, rodape, dir-m, px(2), preto)
	yb := rodape + px(50)
	yStatus := yb
	if duasLinhas {
		yStatus += px(50)
	}
	t.direita("miudo", cortar("miudo", status, dir-m), dir, yStatus, escuro)
	x = m
	for i, p := range cfg.Pessoas {
		nome := p.Nome
		if larguraNomes > dir-m { // muita gente: cada nome fica com a sua fatia
			nome = cortar("miudo", nome, (dir-m)/len(cfg.Pessoas)-px(80))
		}
		t.selo(cfg, i, float64(x+px(23)), float64(yb-estilos["miudo"].Sobe/2))
		x = t.texto("miudo", nome, x+px(56), yb, preto) + px(24)
	}
	return t, proximo, rodape
}

// mes desenha o mês do dia em foco, com destaque para os dias que têm algo marcado.
func (t tela) mes(evs []Evento, foco, hoje time.Time, dir, y int) int {
	cel, lin := px(50), px(43)
	x0 := dir - 7*cel + px(6)
	centro := func(col int) int { return x0 + col*cel + cel/2 }
	inicio := int(nomes().inicio)
	for i := range 7 {
		l := nomes().iniciais[(i+inicio)%7]
		t.texto("miudo", l, centro(i)-largura("miudo", l)/2, y+estilos["miudo"].Sobe, cinza)
	}
	y += lin
	prim := time.Date(foco.Year(), foco.Month(), 1, 0, 0, 0, 0, foco.Location())
	col := (int(prim.Weekday()) - inicio + 7) % 7
	for d := prim; d.Month() == prim.Month(); d = d.AddDate(0, 0, 1) {
		s, es, cor := fmt.Sprint(d.Day()), "miudo", uint8(cinza)
		for _, e := range evs {
			if toca(e, d) {
				es, cor = "miudoforte", preto
				break
			}
		}
		base := y + estilos["miudo"].Sobe
		if d.Equal(foco) {
			t.disco(float64(centro(col)), float64(base-estilos["miudo"].Sobe/2), float64(px(22)), preto)
			es, cor = "miudoforte", branco
		} else if d.Equal(hoje) {
			t.ret(centro(col)-px(16), base+px(5), px(32), px(3), preto)
		}
		t.texto(es, s, centro(col)-largura(es, s)/2, base, cor)
		if col++; col == 7 && d.AddDate(0, 0, 1).Month() == d.Month() {
			col, y = 0, y+lin
		}
	}
	return y + estilos["miudo"].Sobe
}

func telaAviso(w, h int, titulo string, linhas ...string) tela {
	t := novaTela(w, h)
	m := px(56)
	y := h / 3
	t.ret(m, y, w-2*m, px(6), preto)
	y += px(90)
	t.texto("titulo", titulo, m, y, preto)
	y += px(90)
	for _, l := range linhas {
		for _, s := range quebrar("texto", l, w-2*m, 4) {
			t.texto("texto", s, m, y, escuro)
			y += px(60)
		}
		y += px(14)
	}
	return t
}
