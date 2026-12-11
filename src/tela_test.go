package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
)

// Agendas aleatórias, das vazias às lotadas: as páginas sempre avançam, acabam e nunca invadem o rodapé.
func TestPaginas(t *testing.T) {
	defer carregarFontes(1072)
	defer definirIdioma("pt")
	rnd := rand.New(rand.NewSource(1))
	palavras := strings.Fields("reunião dentista da escola aniversário supercalifragilisticoexpialidosoeaindamaiscomprido buscar no aeroporto às com João médico 家长会 看牙医 周末带孩子去动物园看熊猫然后去奶奶家吃饭庆祝生日")
	for caso := 0; caso < 120; caso++ {
		tam := [][2]int{{1072, 1448}, {1236, 1648}, {1264, 1680}}[caso%3]
		if err := carregarFontes(tam[0]); err != nil {
			t.Fatal(err)
		}
		cfg := &Config{Fuso: sp}
		definirIdioma([]string{"pt", "en", "es", "zh"}[(caso/3)%4])
		for i := 0; i <= rnd.Intn(7); i++ {
			cfg.Pessoas = append(cfg.Pessoas, Pessoa{Nome: []string{"Maria Aparecida", "Zé", "王芳", "Ana", "Wanderley", "王伟", "Casa"}[i]})
		}
		cfg.siglas()
		agora := time.Date(2026, time.Month(1+rnd.Intn(12)), 1+rnd.Intn(28), rnd.Intn(24), 0, 0, 0, sp)
		var evs []Evento
		for i := rnd.Intn([]int{1, 10, 60, 400}[caso%4]); i > 0; i-- {
			e := Evento{DiaTodo: rnd.Intn(4) == 0, Quem: rnd.Perm(len(cfg.Pessoas))[:1+rnd.Intn(min(3, len(cfg.Pessoas)))]}
			e.Titulo = strings.Join(palavras[:1+rnd.Intn(len(palavras))], " ")
			rnd.Shuffle(len(palavras), func(i, j int) { palavras[i], palavras[j] = palavras[j], palavras[i] })
			e.Inicio = meiaNoite(agora).AddDate(0, 0, rnd.Intn(40)-5)
			e.Fim = e.Inicio.AddDate(0, 0, 1+rnd.Intn(4))
			if !e.DiaTodo {
				e.Inicio = e.Inicio.Add(time.Duration(rnd.Intn(96)) * 15 * time.Minute)
				e.Fim = e.Inicio.Add(time.Duration(rnd.Intn(40)) * time.Hour)
				e.Local = palavras[0]
			}
			evs = append(evs, e)
		}
		evs = juntar(evs)
		foco := meiaNoite(agora)
		for pag := 0; !foco.IsZero(); pag++ {
			if pag > 60 {
				t.Fatal("paginação não termina")
			}
			tl, prox, rodape := desenhar(cfg, evs, foco, agora, tam[0], tam[1], "Maria Aparecida parou em 08/12 14:00")
			for _, p := range tl.Pix[(rodape-px(10))*tl.Stride : rodape*tl.Stride] {
				if p != branco {
					t.Fatalf("caso %d página %d: texto em cima do rodapé", caso, pag)
				}
			}
			for y := 0; y < tl.h; y++ {
				for _, p := range tl.Pix[(y+1)*tl.Stride-px(50) : (y+1)*tl.Stride] {
					if p != branco {
						t.Fatalf("caso %d página %d: passou da margem direita em y=%d", caso, pag, y)
					}
				}
			}
			if d := os.Getenv("GRAVAR_TELAS"); d != "" && pag < 2 {
				gravarPNG(fmt.Sprintf("%s/caso%03d-%d.png", d, caso, pag), tl)
			}
			if !prox.IsZero() && !prox.After(foco) {
				t.Fatal("página não avançou")
			}
			foco = prox
		}
	}
}
