package main

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Evento struct {
	Titulo, Local string
	Inicio, Fim   time.Time // Fim é exclusivo
	DiaTodo       bool
	Quem          []int // índices em Config.Pessoas
}

// esconder cuida do que foi marcado como particular: a tela fica na sala, então aparece só que está ocupado.
func (e *Evento) esconder(visibilidade string) {
	if v := strings.ToLower(visibilidade); v == "private" || v == "confidential" {
		e.Titulo, e.Local = T("Compromisso particular"), ""
	}
}

type prop struct {
	params map[string]string
	valor  string
}

type vevento map[string][]prop

func (v vevento) um(nome string) (prop, bool) {
	if p := v[nome]; len(p) > 0 {
		return p[0], true
	}
	return prop{}, false
}

// lerICS devolve os compromissos que tocam o intervalo [de, ate), com as repetições expandidas.
func lerICS(dados []byte, de, ate time.Time, local *time.Location) ([]Evento, []string) {
	eventos, fusos := separar(dados)
	p := &leitor{local: local, fusos: fusos}

	// Ocorrências alteradas ou canceladas substituem a data original da série.
	trocadas := map[string]bool{}
	for _, v := range eventos {
		if r, ok := v.um("RECURRENCE-ID"); ok {
			if t, _, err := p.data(r); err == nil {
				uid, _ := v.um("UID")
				trocadas[uid.valor+"|"+strconv.FormatInt(t.Unix(), 10)] = true
			}
		}
	}

	var saida []Evento
	for _, v := range eventos {
		evs, err := p.expandir(v, trocadas, ate)
		if err != nil {
			p.avisos = append(p.avisos, err.Error())
		}
		for _, e := range evs {
			if e.Inicio.Before(ate) && (e.Fim.After(de) || e.Inicio.Equal(de)) {
				saida = append(saida, e)
			}
		}
	}
	return saida, p.avisos
}

// separar quebra o arquivo em VEVENTs e no deslocamento padrão de cada VTIMEZONE.
func separar(dados []byte) ([]vevento, map[string]int) {
	dados = bytes.ReplaceAll(dados, []byte("\r\n"), []byte("\n"))
	dados = bytes.ReplaceAll(dados, []byte("\n "), nil) // linhas dobradas
	dados = bytes.ReplaceAll(dados, []byte("\n\t"), nil)

	var eventos []vevento
	fusos := map[string]int{}
	var pilha []string
	var atual vevento
	var tzid string
	for _, linha := range strings.Split(string(dados), "\n") {
		nome, pr, ok := quebrarLinha(linha)
		if !ok {
			continue
		}
		dentro := ""
		if len(pilha) > 0 {
			dentro = pilha[len(pilha)-1]
		}
		switch {
		case nome == "BEGIN":
			pilha = append(pilha, strings.ToUpper(pr.valor))
			if strings.EqualFold(pr.valor, "VEVENT") {
				atual = vevento{}
			}
		case nome == "END":
			if dentro == "VEVENT" {
				eventos = append(eventos, atual)
			}
			if len(pilha) > 0 {
				pilha = pilha[:len(pilha)-1]
			}
		case dentro == "VEVENT": // o que está em VALARM fica de fora
			atual[nome] = append(atual[nome], pr)
		case dentro == "VTIMEZONE" && nome == "TZID":
			tzid = pr.valor
		case dentro == "STANDARD" && nome == "TZOFFSETTO":
			if n, err := strconv.Atoi(pr.valor); err == nil && len(pr.valor) >= 5 {
				n, _ = strconv.Atoi(pr.valor[:5])
				fusos[tzid] = (n/100)*3600 + (n%100)*60
			}
		}
	}
	return eventos, fusos
}

// quebrarLinha separa NOME;PARAM="x:y":valor respeitando aspas.
func quebrarLinha(l string) (string, prop, bool) {
	aspas, corte := false, -1
	var partes []string
	ini := 0
	for i := 0; i < len(l) && corte < 0; i++ {
		switch c := l[i]; {
		case c == '"':
			aspas = !aspas
		case aspas:
		case c == ';' || c == ':':
			partes = append(partes, l[ini:i])
			ini = i + 1
			if c == ':' {
				corte = i
			}
		}
	}
	if corte < 0 {
		return "", prop{}, false
	}
	pr := prop{valor: strings.TrimSpace(l[corte+1:]), params: map[string]string{}}
	for _, p := range partes[1:] {
		k, v, _ := strings.Cut(p, "=")
		pr.params[strings.ToUpper(k)] = strings.Trim(v, `"`)
	}
	return strings.ToUpper(strings.TrimPrefix(partes[0], "\xef\xbb\xbf")), pr, true
}

type leitor struct {
	local  *time.Location
	fusos  map[string]int
	avisos []string
}

func (p *leitor) fuso(tzid string) *time.Location {
	if tzid == "" {
		return p.local
	}
	nomes := []string{tzid, fusosWindows[tzid]}
	if s := strings.Split(tzid, "/"); len(s) > 2 { // "/softwares.org/America/Sao_Paulo"
		nomes = append(nomes, strings.Join(s[len(s)-2:], "/"))
	}
	for _, n := range nomes {
		if n == "" || n == "Local" {
			continue
		}
		if l, err := time.LoadLocation(n); err == nil {
			return l
		}
	}
	// shortcut: fuso personalizado usa só o horário padrão, sem horário de verão; ler as regras do VTIMEZONE se aparecer um caso real.
	if s, ok := p.fusos[tzid]; ok {
		return time.FixedZone(tzid, s)
	}
	p.avisos = append(p.avisos, Tf("fuso desconhecido: %s", tzid))
	return p.local
}

func (p *leitor) data(pr prop) (t time.Time, diaTodo bool, err error) {
	v := pr.valor
	switch {
	case len(v) == 8:
		t, err = time.ParseInLocation("20060102", v, p.local)
		return t, true, err
	case strings.HasSuffix(v, "Z"):
		t, err = time.Parse("20060102T150405Z", v)
	default:
		t, err = time.ParseInLocation("20060102T150405", v, p.fuso(pr.params["TZID"]))
	}
	return t, false, err
}

// datas lê EXDATE e RDATE, que aceitam várias datas por linha.
func (p *leitor) datas(prs []prop) (todas []time.Time, soDia map[string]bool) {
	soDia = map[string]bool{}
	for _, pr := range prs {
		for _, v := range strings.Split(pr.valor, ",") {
			t, dia, err := p.data(prop{pr.params, v})
			if err != nil {
				continue
			}
			todas = append(todas, t)
			if dia {
				soDia[v] = true
			}
		}
	}
	return
}

func (p *leitor) expandir(v vevento, trocadas map[string]bool, ate time.Time) ([]Evento, error) {
	if s, _ := v.um("STATUS"); strings.EqualFold(s.valor, "CANCELLED") {
		return nil, nil
	}
	ini, ok := v.um("DTSTART")
	if !ok {
		return nil, nil
	}
	inicio, diaTodo, err := p.data(ini)
	if err != nil {
		return nil, errors.New(Tf("DTSTART inválido: %v", err))
	}

	duracao, dias := time.Duration(0), 1
	if f, ok := v.um("DTEND"); ok {
		if fim, _, err := p.data(f); err == nil && fim.After(inicio) {
			duracao = fim.Sub(inicio)
			dias = int((duracao + 12*time.Hour) / (24 * time.Hour))
		}
	} else if d, ok := v.um("DURATION"); ok {
		duracao = lerDuracao(d.valor)
		dias = max(1, int(duracao/(24*time.Hour)))
	}

	titulo, _ := v.um("SUMMARY")
	lugar, _ := v.um("LOCATION")
	modelo := Evento{Titulo: limpar(titulo.valor), Local: limpar(lugar.valor), DiaTodo: diaTodo}
	classe, _ := v.um("CLASS")
	modelo.esconder(classe.valor)
	if modelo.Titulo == "" {
		modelo.Titulo = T("(sem título)")
	}
	criar := func(t time.Time) Evento {
		e := modelo
		e.Inicio, e.Fim = t.In(p.local), t.Add(duracao).In(p.local)
		if diaTodo {
			e.Fim = t.AddDate(0, 0, dias)
		}
		return e
	}

	_, alterada := v.um("RECURRENCE-ID")
	rr, repete := v.um("RRULE")
	if alterada || (!repete && len(v["RDATE"]) == 0) {
		return []Evento{criar(inicio)}, nil
	}

	inicios := []time.Time{inicio}
	var erro error
	if repete {
		if r, err := lerRegra(rr.valor, p.local, diaTodo); err != nil {
			erro = errors.New(Tf("repetição não suportada (%s): %v", rr.valor, err))
		} else {
			inicios = r.expandir(inicio, ate)
		}
	}
	extras, _ := p.datas(v["RDATE"])
	inicios = append(inicios, extras...)

	fora := map[int64]bool{}
	excluidas, foraDia := p.datas(v["EXDATE"])
	for _, t := range excluidas {
		fora[t.Unix()] = true
	}
	uid, _ := v.um("UID")
	var evs []Evento
	for _, t := range inicios {
		if fora[t.Unix()] || foraDia[t.Format("20060102")] || trocadas[uid.valor+"|"+strconv.FormatInt(t.Unix(), 10)] {
			continue
		}
		fora[t.Unix()] = true // RDATE repetindo uma data da regra
		evs = append(evs, criar(t))
	}
	return evs, erro
}

func lerDuracao(s string) (d time.Duration) {
	n := 0
	for _, c := range strings.TrimLeft(s, "+P") {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
			continue
		}
		d += time.Duration(n) * map[rune]time.Duration{'W': 7 * 24 * time.Hour, 'D': 24 * time.Hour, 'H': time.Hour, 'M': time.Minute, 'S': time.Second}[c]
		n = 0
	}
	return d
}

// ---- RRULE ----

type diaSemana struct {
	n  int // 0 = todos; 1 = primeiro; -1 = último
	wd time.Weekday
}

type regra struct {
	freq                   string
	intervalo, contagem    int
	ateInstante            time.Time
	ateDia                 string
	porDia                 []diaSemana
	porDiaMes, porMes, pos []int
	inicioSemana           time.Weekday
}

var siglas = map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}

func lerRegra(s string, local *time.Location, diaTodo bool) (r regra, err error) {
	r.intervalo, r.inicioSemana = 1, time.Monday
	inteiros := func(v string) (l []int) {
		for _, x := range strings.Split(v, ",") {
			n, e := strconv.Atoi(x)
			if e != nil {
				err = e
			}
			l = append(l, n)
		}
		return
	}
	for _, par := range strings.Split(strings.ToUpper(s), ";") {
		k, v, _ := strings.Cut(par, "=")
		switch k {
		case "FREQ":
			r.freq = v
		case "INTERVAL":
			r.intervalo = max(1, inteiros(v)[0])
		case "COUNT":
			r.contagem = inteiros(v)[0]
		case "UNTIL":
			switch {
			case len(v) < 8:
				err = fmt.Errorf("UNTIL %q", v)
			case diaTodo || len(v) == 8:
				r.ateDia = v[:8]
			case strings.HasSuffix(v, "Z"):
				r.ateInstante, err = time.Parse("20060102T150405Z", v)
			default:
				r.ateInstante, err = time.ParseInLocation("20060102T150405", v, local)
			}
		case "BYDAY":
			for _, x := range strings.Split(v, ",") {
				if len(x) < 2 {
					return r, fmt.Errorf("BYDAY %q", x)
				}
				wd, ok := siglas[x[len(x)-2:]]
				if !ok {
					return r, fmt.Errorf("BYDAY %q", x)
				}
				n := 0
				if len(x) > 2 {
					n = inteiros(x[:len(x)-2])[0]
				}
				r.porDia = append(r.porDia, diaSemana{n, wd})
			}
		case "BYMONTHDAY":
			r.porDiaMes = inteiros(v)
		case "BYMONTH":
			r.porMes = inteiros(v)
		case "BYSETPOS":
			r.pos = inteiros(v)
		case "WKST":
			r.inicioSemana = siglas[v]
		case "":
		default:
			if !strings.HasPrefix(k, "X-") {
				err = fmt.Errorf("%s", k)
			}
		}
	}
	if r.freq != "DAILY" && r.freq != "WEEKLY" && r.freq != "MONTHLY" && r.freq != "YEARLY" {
		err = fmt.Errorf("FREQ %q", r.freq)
	}
	return r, err
}

func contem(l []int, n int) bool {
	for _, x := range l {
		if x == n {
			return true
		}
	}
	return false
}

// expandir lista os inícios até `ate`. As contas são feitas em dias de calendário (UTC à meia-noite)
// e a hora só entra no final, para o horário de verão não deslocar nada.
func (r regra) expandir(inicio, ate time.Time) (saida []time.Time) {
	a, m, d := inicio.Date()
	hh, mm, ss := inicio.Clock()
	dia := func(a int, m time.Month, d int) time.Time { return time.Date(a, m, d, 0, 0, 0, 0, time.UTC) }
	base := dia(a, m, d)
	limite := dia(ate.Date()).AddDate(0, 0, 1)

	porDia, porDiaMes, porMes := r.porDia, r.porDiaMes, r.porMes
	switch {
	case len(porDia) > 0 || len(porDiaMes) > 0:
	case r.freq == "WEEKLY":
		porDia = []diaSemana{{0, base.Weekday()}}
	case r.freq == "MONTHLY":
		porDiaMes = []int{d}
	case r.freq == "YEARLY":
		porDiaMes = []int{d}
		if len(porMes) == 0 {
			porMes = []int{int(m)}
		}
	}

	vistos := 0
	for n := 0; ; n++ {
		var de, fim time.Time // período [de, fim)
		switch k := n * r.intervalo; r.freq {
		case "DAILY":
			de = base.AddDate(0, 0, k)
			fim = de.AddDate(0, 0, 1)
		case "WEEKLY":
			de = base.AddDate(0, 0, 7*k-(int(base.Weekday())-int(r.inicioSemana)+7)%7)
			fim = de.AddDate(0, 0, 7)
		case "MONTHLY":
			de = dia(a, m+time.Month(k), 1)
			fim = de.AddDate(0, 1, 0)
		case "YEARLY":
			de = dia(a+k, 1, 1)
			fim = de.AddDate(1, 0, 0)
		}
		if de.After(limite) {
			return saida
		}

		var dias []time.Time
		for t := de; t.Before(fim); t = t.AddDate(0, 0, 1) {
			if len(porMes) > 0 && !contem(porMes, int(t.Month())) {
				continue
			}
			noMes := dia(t.Year(), t.Month()+1, 0).Day()
			if len(porDiaMes) > 0 && !contem(porDiaMes, t.Day()) && !contem(porDiaMes, t.Day()-noMes-1) {
				continue
			}
			if len(porDia) > 0 {
				ok := false
				for _, s := range porDia {
					if s.wd != t.Weekday() {
						continue
					}
					i, total := t.Day(), noMes // ordinal dentro do mês
					if r.freq == "YEARLY" && len(porMes) == 0 {
						i, total = t.YearDay(), dia(t.Year(), 12, 31).YearDay()
					}
					ok = ok || s.n == 0 || r.freq == "DAILY" || r.freq == "WEEKLY" ||
						s.n == (i-1)/7+1 || s.n == -((total-i)/7+1)
				}
				if !ok {
					continue
				}
			}
			dias = append(dias, t)
		}

		if len(r.pos) > 0 {
			var escolhidos []time.Time
			for i, t := range dias {
				if contem(r.pos, i+1) || contem(r.pos, i-len(dias)) {
					escolhidos = append(escolhidos, t)
				}
			}
			dias = escolhidos
		}

		for _, t := range dias {
			if t.Before(base) {
				continue
			}
			inst := time.Date(t.Year(), t.Month(), t.Day(), hh, mm, ss, 0, inicio.Location())
			if inst.After(ate) ||
				(r.ateDia != "" && t.Format("20060102") > r.ateDia) ||
				(!r.ateInstante.IsZero() && inst.After(r.ateInstante)) ||
				(r.contagem > 0 && vistos >= r.contagem) {
				return saida
			}
			vistos++
			saida = append(saida, inst)
		}
	}
}

// ---- texto ----

var escapes = strings.NewReplacer(`\n`, " ", `\N`, " ", `\,`, ",", `\;`, ";", `\\`, `\`)

// limpar deixa só o que a fonte sabe desenhar. Emojis saem.
func limpar(s string) string {
	s = escapes.Replace(s)
	runas := []rune(s)
	var b strings.Builder
	for i := 0; i < len(runas); i++ {
		if i+1 < len(runas) {
			if c, ok := acentos[string(runas[i:i+2])]; ok {
				b.WriteString(c)
				i++
				continue
			}
		}
		if c := runas[i]; c == '\t' || c == ' ' {
			b.WriteRune(' ')
		} else if temGlifo(c) {
			b.WriteRune(c)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// juntar ordena e funde o mesmo compromisso quando ele está na agenda de mais de uma pessoa.
func juntar(todos []Evento) []Evento {
	sort.SliceStable(todos, func(i, j int) bool {
		a, b := todos[i], todos[j]
		if !a.Inicio.Equal(b.Inicio) {
			return a.Inicio.Before(b.Inicio)
		}
		if a.DiaTodo != b.DiaTodo {
			return a.DiaTodo
		}
		return a.Titulo < b.Titulo
	})
	var saida []Evento
	onde := map[string]int{}
	for _, e := range todos {
		// "Ocupado" de duas pessoas no mesmo horário também se funde, o que continua verdadeiro.
		k := fmt.Sprint(strings.ToLower(e.Titulo), e.Inicio.Unix(), e.Fim.Unix(), e.DiaTodo)
		if i, ok := onde[k]; ok {
			for _, q := range e.Quem {
				if !contem(saida[i].Quem, q) {
					saida[i].Quem = append(saida[i].Quem, q)
				}
			}
			sort.Ints(saida[i].Quem)
			continue
		}
		onde[k] = len(saida)
		e.Quem = append([]int(nil), e.Quem...)
		saida = append(saida, e)
	}
	return saida
}
