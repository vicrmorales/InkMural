package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func init() {
	if err := carregarFontes(1072); err != nil {
		panic(err)
	}
}

var sp, _ = time.LoadLocation("America/Sao_Paulo")

func ler(t *testing.T, corpo, de, ate string) []string {
	t.Helper()
	d1, _ := time.ParseInLocation("2006-01-02", de, sp)
	d2, _ := time.ParseInLocation("2006-01-02", ate, sp)
	evs, avisos := lerICS([]byte("BEGIN:VCALENDAR\r\n"+strings.ReplaceAll(strings.TrimSpace(corpo), "\n", "\r\n")+"\r\nEND:VCALENDAR\r\n"), d1, d2, sp)
	var s []string
	for _, e := range juntar(evs) {
		f := "02/01 15:04"
		if e.DiaTodo {
			f = "02/01"
		}
		s = append(s, e.Inicio.Format(f)+"-"+e.Fim.Format(f)+" "+e.Titulo)
	}
	for _, a := range avisos {
		s = append(s, "AVISO "+a)
	}
	return s
}

func TestLerICS(t *testing.T) {
	casos := []struct{ nome, corpo, quer string }{
		{"UTC, alarme ignorado, linha dobrada, escape", `
BEGIN:VEVENT
DTSTART:20261209T170000Z
DTEND:20261209T180000Z
SUMMARY:Dentista\, limpe
 za
BEGIN:VALARM
SUMMARY:errado
TRIGGER:-PT10M
END:VALARM
END:VEVENT`, "09/12 14:00-09/12 15:00 Dentista, limpeza"},
		{"fuso do Outlook e de outro país", `
BEGIN:VEVENT
DTSTART;TZID=E. South America Standard Time:20261210T090000
DTEND;TZID=E. South America Standard Time:20261210T100000
SUMMARY:A
END:VEVENT
BEGIN:VEVENT
DTSTART;TZID="America/New_York":20261211T090000
DURATION:PT1H30M
SUMMARY:B
END:VEVENT`, "10/12 09:00-10/12 10:00 A|11/12 11:00-11/12 12:30 B"},
		{"fuso personalizado cai no VTIMEZONE", `
BEGIN:VTIMEZONE
TZID:Meu Fuso
BEGIN:STANDARD
TZOFFSETFROM:-0300
TZOFFSETTO:-0430
END:STANDARD
END:VTIMEZONE
BEGIN:VEVENT
DTSTART;TZID=Meu Fuso:20261210T090000
SUMMARY:A
END:VEVENT`, "10/12 10:30-10/12 10:30 A"},
		{"dia todo com vários dias", `
BEGIN:VEVENT
DTSTART;VALUE=DATE:20261220
DTEND;VALUE=DATE:20261225
SUMMARY:Viagem
END:VEVENT`, "20/12-25/12 Viagem"},
		{"série com exceção, alteração e cancelamento", `
BEGIN:VEVENT
UID:x
DTSTART;TZID=America/Sao_Paulo:20200106T190000
DTEND;TZID=America/Sao_Paulo:20200106T200000
RRULE:FREQ=WEEKLY;BYDAY=MO
EXDATE;TZID=America/Sao_Paulo:20261207T190000
SUMMARY:Natação
END:VEVENT
BEGIN:VEVENT
UID:x
RECURRENCE-ID;TZID=America/Sao_Paulo:20261214T190000
DTSTART;TZID=America/Sao_Paulo:20261215T200000
DTEND;TZID=America/Sao_Paulo:20261215T210000
SUMMARY:Natação (mudou)
END:VEVENT
BEGIN:VEVENT
UID:x
RECURRENCE-ID:20261221T220000Z
DTSTART:20261221T220000Z
STATUS:CANCELLED
SUMMARY:Natação
END:VEVENT`, "15/12 20:00-15/12 21:00 Natação (mudou)|28/12 19:00-28/12 20:00 Natação"},
		{"particular não mostra título nem lugar", `
BEGIN:VEVENT
DTSTART:20261209T170000Z
CLASS:PRIVATE
SUMMARY:Segredo
LOCATION:Segredo
END:VEVENT`, "09/12 14:00-09/12 14:00 Compromisso particular"},
		{"emoji sai, acento separado do iPhone junta", "BEGIN:VEVENT\nDTSTART;VALUE=DATE:20261212\nSUMMARY:🎂 Aniversa\u0301rio da Joa\u0303o\nEND:VEVENT", "12/12-13/12 Aniversário da João"},
		{"repetição desconhecida avisa e mostra a primeira", `
BEGIN:VEVENT
DTSTART:20261209T170000Z
RRULE:FREQ=HOURLY
SUMMARY:A
END:VEVENT`, `09/12 14:00-09/12 14:00 A|AVISO repetição não suportada (FREQ=HOURLY): FREQ "HOURLY"`},
		{"aniversário com UNTIL em UTC e dia todo", `
BEGIN:VEVENT
DTSTART;VALUE=DATE:20201210
RRULE:FREQ=YEARLY;UNTIL=20261210T000000Z
SUMMARY:A
END:VEVENT`, "10/12-11/12 A"},
	}
	for _, c := range casos {
		if tem := strings.Join(ler(t, c.corpo, "2026-12-01", "2027-01-01"), "|"); tem != c.quer {
			t.Errorf("%s:\n tem  %s\n quer %s", c.nome, tem, c.quer)
		}
	}
}

func TestLixoNaoDerruba(t *testing.T) {
	for _, s := range []string{"", "BEGIN:VEVENT", "END:VEVENT\nEND:VEVENT", "BEGIN:VEVENT\nDTSTART:\nRRULE:\nEND:VEVENT",
		"BEGIN:VEVENT\nDTSTART:20261209\nRRULE:FREQ=MONTHLY;BYDAY=X;INTERVAL=;COUNT=a;UNTIL=1\nEXDATE:,\nRDATE:z\nDURATION:P\nEND:VEVENT",
		"BEGIN:VTIMEZONE\nBEGIN:STANDARD\nTZOFFSETTO:1\nEND:STANDARD"} {
		lerICS([]byte(s), time.Now(), time.Now().AddDate(0, 1, 0), sp)
	}
}

func TestJuntarPessoas(t *testing.T) {
	a := Evento{Titulo: "Jantar", Inicio: time.Unix(100, 0), Fim: time.Unix(200, 0), Quem: []int{1}}
	b := a
	b.Quem = []int{0}
	if r := juntar([]Evento{a, b}); len(r) != 1 || fmt.Sprint(r[0].Quem) != "[0 1]" {
		t.Errorf("%+v", r)
	}
}

// Confere a expansão contra uma lista gerada pelo python-dateutil (RRULE_CASOS=arquivo.json).
func TestContraDateutil(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("RRULE_CASOS"))
	if err != nil {
		t.Skip("sem RRULE_CASOS")
	}
	var casos []struct {
		Inicio, Fuso, Regra, Ate string
		Datas                    []string
	}
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	erros := 0
	for _, c := range casos {
		loc, _ := time.LoadLocation(c.Fuso)
		ini, _ := time.ParseInLocation("20060102T150405", c.Inicio, loc)
		ate, _ := time.ParseInLocation("20060102T150405", c.Ate, loc)
		r, err := lerRegra(c.Regra, loc, false)
		if err != nil {
			t.Fatal(c.Regra, err)
		}
		tem := []string{}
		for _, d := range r.expandir(ini, ate) {
			tem = append(tem, d.UTC().Format("20060102T150405"))
		}
		if fmt.Sprint(tem) != fmt.Sprint(c.Datas) {
			if erros++; erros < 5 {
				t.Errorf("%s %s\n tem  %v\n quer %v", c.Inicio, c.Regra, tem, c.Datas)
			}
		}
	}
	t.Logf("%d regras, %d diferenças", len(casos), erros)
}
