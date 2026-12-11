package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// Telas de exemplo para o README do GitHub (IMAGENS_README=pasta). Dados inventados.
func TestImagensReadme(t *testing.T) {
	pasta := os.Getenv("IMAGENS_README")
	if pasta == "" {
		t.Skip("sem IMAGENS_README")
	}
	defer definirIdioma("pt")
	defer carregarFontes(1072)
	carregarFontes(1236)
	ny, _ := time.LoadLocation("America/New_York")
	agora := time.Date(2026, 10, 14, 7, 40, 0, 0, ny)
	hoje := meiaNoite(agora)

	// título em en, pt, es, zh; dia (0 = hoje); hora e minutos (-1 = dia todo); dias de duração; quem; lugar
	type item struct {
		t        [4]string
		d, h, mi int
		dias     int
		quem     []int
		lugar    string
	}
	agenda := []item{
		{[4]string{"School drop-off", "Levar as crianças na escola", "Llevar a los niños a la escuela", "送孩子上学"}, 0, 7, 50, 0, []int{0}, ""},
		{[4]string{"Team standup", "Reunião da equipe", "Reunión del equipo", "团队例会"}, 0, 9, 0, 0, []int{1}, "Video call"},
		{[4]string{"Dentist", "Dentista", "Dentista", "看牙医"}, 0, 15, 30, 0, []int{1, 2}, "Smile Clinic, 2nd floor"},
		{[4]string{"Soccer practice", "Treino de futebol", "Entrenamiento de fútbol", "足球训练"}, 0, 17, 0, 0, []int{3}, "City Park field 4"},
		{[4]string{"Pizza night", "Noite da pizza", "Noche de pizza", "披萨之夜"}, 0, 19, 30, 0, []int{0, 1, 2, 3}, ""},
		{[4]string{"Piano lesson", "Aula de piano", "Clase de piano", "钢琴课"}, 1, 16, 0, 0, []int{2}, ""},
		{[4]string{"Parent-teacher meeting", "Reunião de pais", "Reunión de padres", "家长会"}, 1, 18, 0, 0, []int{0, 1}, ""},
		{[4]string{"Grandma's birthday", "Aniversário da vó", "Cumpleaños de la abuela", "奶奶的生日"}, 2, 19, 0, 0, []int{0, 1, 2, 3}, ""},
		{[4]string{"Camping trip", "Acampamento", "Campamento", "露营"}, 3, -1, 0, 2, []int{0, 3}, ""},
		{[4]string{"Farmers market", "Feira", "Mercado", "农贸市场"}, 3, 9, 0, 0, []int{1}, ""},
		{[4]string{"Recycling pickup", "Coleta de recicláveis", "Recolección de reciclaje", "回收日"}, 5, -1, 0, 1, []int{1}, ""},
		{[4]string{"Flu shots", "Vacina da gripe", "Vacuna contra la gripe", "打流感疫苗"}, 6, 10, 0, 0, []int{2, 3}, ""},
		{[4]string{"Book club", "Clube do livro", "Club de lectura", "读书会"}, 6, 20, 0, 0, []int{1}, ""},
		{[4]string{"Science fair", "Feira de ciências", "Feria de ciencias", "科学展"}, 8, 13, 0, 0, []int{2}, ""},
		{[4]string{"Car service", "Revisão do carro", "Servicio del auto", "汽车保养"}, 9, 8, 30, 0, []int{0}, ""},
		{[4]string{"Leo's swim meet", "Competição de natação do Leo", "Competencia de natación de Leo", "小乐的游泳比赛"}, 10, 10, 0, 0, []int{0, 1, 3}, ""},
		{[4]string{"Halloween party", "Festa de Halloween", "Fiesta de Halloween", "万圣节派对"}, 17, 18, 0, 0, []int{0, 1, 2, 3}, ""},
		{[4]string{"Dentist", "Dentista", "Dentista", "看牙医"}, 20, 9, 0, 0, []int{3}, ""},
		{[4]string{"Family trip", "Viagem em família", "Viaje familiar", "家庭旅行"}, 22, -1, 0, 3, []int{0, 1, 2, 3}, ""},
	}
	gente := [4][]string{{"Dad", "Mom", "Emma", "Leo"}, {"Pai", "Mãe", "Emma", "Leo"}, {"Papá", "Mamá", "Emma", "Leo"}, {"爸爸", "妈妈", "小艾", "小乐"}}
	for i, id := range []string{"en", "pt", "es", "zh"} {
		definirIdioma(id)
		cfg := &Config{Fuso: ny}
		for _, n := range gente[i] {
			cfg.Pessoas = append(cfg.Pessoas, Pessoa{Nome: n})
		}
		cfg.siglas()
		var evs []Evento
		for _, a := range agenda {
			e := Evento{Titulo: a.t[i], Local: a.lugar, Quem: a.quem}
			if a.h < 0 {
				e.DiaTodo, e.Inicio, e.Fim = true, hoje.AddDate(0, 0, a.d), hoje.AddDate(0, 0, a.d+a.dias)
			} else {
				e.Inicio = hoje.AddDate(0, 0, a.d).Add(time.Duration(a.h)*time.Hour + time.Duration(a.mi)*time.Minute)
				e.Fim = e.Inicio.Add(time.Hour)
			}
			evs = append(evs, e)
		}
		evs = juntar(evs)
		foco, st := hoje, Tf("atualizado %s", "07:30")
		for pag := 0; !foco.IsZero() && pag < 3; pag++ {
			tl, prox, _ := desenhar(cfg, evs, foco, agora, 1236, 1648, st)
			gravarPNG(fmt.Sprintf("%s/%s-%d.png", pasta, id, pag), tl)
			foco, st = prox, T("toque à esquerda para voltar")
			if id != "en" {
				break
			}
		}
	}
}
