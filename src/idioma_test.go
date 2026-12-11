package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Toda frase passada a T ou Tf tem tradução nos três idiomas, com os mesmos %d e %s,
// e toda letra das traduções existe nas fontes de todos os estilos.
func TestTraducoes(t *testing.T) {
	defer definirIdioma("pt")
	arqs, _ := filepath.Glob("*.go")
	chaves := map[string]bool{}
	chamada := regexp.MustCompile(`\bTf?\(("(?:[^"\\]|\\.)*")`)
	for _, a := range arqs {
		if strings.HasSuffix(a, "_test.go") || a == "idioma.go" {
			continue
		}
		b, _ := os.ReadFile(a)
		for _, m := range chamada.FindAllStringSubmatch(string(b), -1) {
			k, err := strconv.Unquote(m[1])
			if err != nil {
				t.Fatal(m[1], err)
			}
			chaves[k] = true
		}
	}
	if len(chaves) < 60 {
		t.Fatalf("só achei %d frases", len(chaves))
	}
	verbo := regexp.MustCompile(`%(\[\d\])?[-+# 0-9.]*[a-z%]`)
	verbos := func(s string) string {
		var v []string
		for _, m := range verbo.FindAllString(s, -1) {
			v = append(v, m[len(m)-1:])
		}
		sort.Strings(v)
		return strings.Join(v, "")
	}
	for _, id := range []string{"en", "es", "zh"} {
		for k := range chaves {
			tr, ok := traducoes[id][k]
			if !ok {
				t.Errorf("%s: falta %q", id, k)
				continue
			}
			if verbos(tr) != verbos(k) {
				t.Errorf("%s: %q tem %s e o original %s", id, tr, verbos(tr), verbos(k))
			}
		}
		for k := range traducoes[id] {
			if !chaves[k] {
				t.Errorf("%s: %q não é usada", id, k)
			}
		}
	}

	for _, largura := range []int{1072, 1236, 1264} {
		carregarFontes(largura)
		for id, n := range nomesPorIdioma {
			textos := append(append(append(append([]string{}, n.semana...), n.curta...), n.iniciais...), n.meses...)
			textos = append(textos, n.mesesCurtos...)
			for _, tr := range traducoes[id] {
				textos = append(textos, tr)
			}
			for _, s := range textos {
				for _, r := range s {
					for _, estilo := range []string{"texto", "forte", "miudo", "miudoforte", "titulo"} {
						if _, _, ok := glifoDe(estilo, r); !ok && r != ' ' {
							t.Errorf("tela %d, %s: falta %q no estilo %s (rode gerar.py)", largura, id, r, estilo)
						}
					}
				}
			}
		}
	}
	carregarFontes(1072)
	if atlasCJK == nil || len(cjk["texto"].Glifos) < 8000 {
		t.Error("ideogramas não carregaram")
	}
}

func TestConfigIdioma(t *testing.T) {
	defer definirIdioma("pt")
	c, err := lerConfig(strings.NewReader("Maria = m@x.com\nlanguage = en-US\ntimezone = E. South America Standard Time\ninterval = 10\nlight = 2\n王芳 = a@x.com\n王伟 = b@x.com\n"))
	if err != nil {
		t.Fatal(err)
	}
	if idioma != "en" || c.Fuso.String() != "America/Sao_Paulo" || c.Intervalo != 10*time.Minute || c.Luz != 2 ||
		c.Pessoas[1].Sigla != "芳" || c.Pessoas[2].Sigla != "伟" {
		t.Errorf("%s %+v", idioma, c)
	}
	// O erro já sai no idioma pedido, mesmo vindo antes da linha do idioma.
	if _, err := lerConfig(strings.NewReader("Maria\nidioma = es")); err == nil || !strings.Contains(err.Error(), "línea 1") {
		t.Error(err)
	}
	if _, err := lerConfig(strings.NewReader("idioma = fr")); err == nil || !strings.Contains(err.Error(), "\"fr\"") {
		t.Error(err)
	}
	if _, err := lerConfig(strings.NewReader("fuso = Hora de Marte")); err == nil {
		t.Error("aceitou fuso inventado")
	}
	if c, _ := lerConfig(strings.NewReader("zona = Pacific Standard Time_dstoff")); c == nil || c.Fuso.String() != "America/Los_Angeles" {
		t.Error("fuso do Windows sem horário de verão")
	}
}

func TestQuebrarChines(t *testing.T) {
	carregarFontes(1072)
	l := quebrar("texto", "周末带孩子去动物园看熊猫然后去奶奶家吃饭庆祝生日", 400, 2)
	if len(l) != 2 || !strings.HasSuffix(l[1], "…") || largura("texto", l[0]) > 400 || strings.Contains(l[0], "…") {
		t.Errorf("%q", l)
	}
	l = quebrar("texto", "Reunião com a 学校 sobre o passeio", 330, 3)
	if len(l) < 2 || strings.HasPrefix(l[1], " ") {
		t.Errorf("%q", l)
	}
	if limpar("会议🎉（二楼）") != "会议（二楼）" {
		t.Error(limpar("会议🎉（二楼）"))
	}
}

// Uma tela de exemplo em cada idioma, para olhar (TELAS_IDIOMAS=pasta).
func TestTelasIdiomas(t *testing.T) {
	pasta := os.Getenv("TELAS_IDIOMAS")
	if pasta == "" {
		t.Skip("sem TELAS_IDIOMAS")
	}
	defer definirIdioma("pt")
	defer carregarFontes(1072)
	titulos := map[string][]string{
		"pt": {"Reunião de pais na escola", "Dentista", "Aniversário da vó Lúcia", "Viagem para a praia", "Natação", "Supermercado"},
		"en": {"Parent-teacher meeting at school", "Dentist", "Grandma Lucy's birthday", "Beach trip", "Swimming", "Groceries"},
		"es": {"Reunión de padres en la escuela", "Dentista", "Cumpleaños de la abuela Lucía", "Viaje a la playa", "Natación", "Supermercado"},
		"zh": {"学校家长会，请带上成绩单和签字的表格", "看牙医", "奶奶的生日聚会", "去海边旅行", "游泳课", "去超市买菜"},
	}
	gente := map[string][]string{"pt": {"Pai", "Mãe", "Léo"}, "en": {"Dad", "Mom", "Leo"}, "es": {"Papá", "Mamá", "Leo"}, "zh": {"爸爸", "妈妈", "小明"}}
	agora := time.Date(2026, 9, 23, 15, 10, 0, 0, sp) // quarta, com o mês mais longo em espanhol
	hoje := meiaNoite(agora)
	for id, tt := range titulos {
		definirIdioma(id)
		cfg := &Config{Fuso: sp}
		for _, n := range gente[id] {
			cfg.Pessoas = append(cfg.Pessoas, Pessoa{Nome: n})
		}
		cfg.siglas()
		h := func(d, hh, mm int) time.Time {
			return hoje.AddDate(0, 0, d).Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute)
		}
		evs := juntar([]Evento{
			{Titulo: tt[0], Local: "Rua das Flores 120", Inicio: h(0, 8, 30), Fim: h(0, 9, 30), Quem: []int{0, 1}},
			{Titulo: tt[1], Inicio: h(0, 16, 0), Fim: h(0, 17, 0), Quem: []int{2}},
			{Titulo: tt[3], Inicio: hoje.AddDate(0, 0, -1), Fim: hoje.AddDate(0, 0, 3), DiaTodo: true, Quem: []int{1}},
			{Titulo: tt[2], Inicio: hoje.AddDate(0, 0, 1), Fim: hoje.AddDate(0, 0, 2), DiaTodo: true, Quem: []int{0, 1, 2}},
			{Titulo: tt[4], Inicio: h(1, 19, 0), Fim: h(1, 20, 0), Quem: []int{2}},
			{Titulo: tt[5], Inicio: h(9, 10, 0), Fim: h(9, 11, 0), Quem: []int{0}},
			{Titulo: T("Compromisso particular"), Inicio: h(9, 14, 0), Fim: h(9, 15, 0), Quem: []int{1}},
		})
		for _, w := range [][2]int{{1072, 1448}, {1264, 1680}} {
			carregarFontes(w[0])
			tl, _, _ := desenhar(cfg, evs, hoje, agora, w[0], w[1], Tf("%s parou em %s", gente[id][1], diaCurto(agora)+" 14:00"))
			gravarPNG(fmt.Sprintf("%s/%s-%d.png", pasta, id, w[0]), tl)
		}
		gravarPNG(pasta+"/"+id+"-aviso.png", telaAviso(1072, 1448, T("Falta configurar"), Tf("Motivo: %s.", Tf("agendas.txt, linha %d: use Nome = e-mail ou link", 3)),
			T("Corrija pelo computador e abra de novo. O Kindle volta ao normal em 1 minuto.")))
	}
}
