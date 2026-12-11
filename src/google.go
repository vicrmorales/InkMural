package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var apiGoogle = "https://www.googleapis.com/calendar/v3"

// contaGoogle é a conta de serviço do Kindle: um e-mail próprio, com quem cada pessoa compartilha a agenda.
type contaGoogle struct {
	Tipo     string `json:"type"`
	Email    string `json:"client_email"`
	PEM      string `json:"private_key"`
	TokenURI string `json:"token_uri"`

	chave    *rsa.PrivateKey
	token    string
	validade time.Time
}

// abrirGoogle acha a chave na pasta pelo conteúdo, porque o Google baixa o arquivo com um nome aleatório.
func abrirGoogle(pasta string) (*contaGoogle, error) {
	arqs, _ := filepath.Glob(filepath.Join(pasta, "*.json"))
	for _, a := range arqs {
		b, err := os.ReadFile(a)
		c := &contaGoogle{}
		if err != nil || json.Unmarshal(b, c) != nil || c.Tipo != "service_account" {
			continue
		}
		bloco, _ := pem.Decode([]byte(c.PEM))
		if bloco == nil {
			return nil, errors.New(T("a chave do Google está incompleta, baixe outra"))
		}
		k, err := x509.ParsePKCS8PrivateKey(bloco.Bytes)
		if err != nil {
			return nil, errors.New(T("a chave do Google está danificada, baixe outra"))
		}
		c.chave, _ = k.(*rsa.PrivateKey)
		if c.chave == nil {
			return nil, errors.New(T("a chave do Google não é do tipo esperado"))
		}
		return c, nil
	}
	if len(arqs) > 0 {
		return nil, errors.New(T("o arquivo .json da pasta calendario não é a chave de uma conta de serviço do Google"))
	}
	return nil, errors.New(T("falta o arquivo .json com a chave do Google na pasta calendario"))
}

// entrar troca a chave por um acesso de uma hora, só de leitura de compromissos.
func (c *contaGoogle) entrar() error {
	if agora().Before(c.validade) {
		return nil
	}
	h := agora().Unix()
	pedido, _ := json.Marshal(map[string]any{"iss": c.Email, "aud": c.TokenURI, "iat": h, "exp": h + 3600,
		"scope": "https://www.googleapis.com/auth/calendar.events.readonly"})
	b64 := base64.RawURLEncoding.EncodeToString
	jwt := b64([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + b64(pedido)
	resumo := sha256.Sum256([]byte(jwt))
	ass, err := rsa.SignPKCS1v15(rand.Reader, c.chave, crypto.SHA256, resumo[:])
	if err != nil {
		return err
	}
	corpo := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {jwt + "." + b64(ass)}}
	req, err := http.NewRequest("POST", c.TokenURI, strings.NewReader(corpo.Encode()))
	if err != nil {
		return errors.New(T("chave do Google inválida"))
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	codigo, b, err := pedir(req)
	if err != nil {
		return err
	}
	var r struct {
		Token  string `json:"access_token"`
		Dura   int    `json:"expires_in"`
		Erro   string `json:"error"`
		Motivo string `json:"error_description"`
	}
	json.Unmarshal(b, &r)
	if codigo != 200 || r.Token == "" {
		log.Print(Tf("entrada no Google: %d %s %s", codigo, r.Erro, r.Motivo))
		if codigo >= 500 {
			return errors.New(T("Google fora do ar"))
		}
		return errors.New(T("chave do Google recusada"))
	}
	c.token, c.validade = r.Token, agora().Add(time.Duration(r.Dura-60)*time.Second)
	return nil
}

type respostaGoogle struct {
	Acesso  string            `json:"accessRole"`
	Itens   []json.RawMessage `json:"items"`
	Proxima string            `json:"nextPageToken,omitempty"`
}

// baixar traz os compromissos do período já com as repetições abertas pelo próprio Google.
func (c *contaGoogle) baixar(agenda string, de, ate time.Time) ([]byte, error) {
	if err := c.entrar(); err != nil {
		return nil, err
	}
	q := url.Values{"singleEvents": {"true"}, "orderBy": {"startTime"}, "maxResults": {"2500"}, "maxAttendees": {"1"},
		"timeMin": {de.Format(time.RFC3339)}, "timeMax": {ate.Format(time.RFC3339)},
		"fields": {"accessRole,nextPageToken,items(summary,location,visibility,eventType,start,end,attendees(self,responseStatus))"}}
	var tudo respostaGoogle
	for {
		req, err := http.NewRequest("GET", apiGoogle+"/calendars/"+url.PathEscape(agenda)+"/events?"+q.Encode(), nil)
		if err != nil {
			return nil, errors.New(T("endereço de agenda inválido"))
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		codigo, b, err := pedir(req)
		if err != nil {
			return nil, err
		}
		if codigo != 200 {
			return nil, c.explicar(codigo, b)
		}
		var r respostaGoogle
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, errors.New(T("resposta estranha do Google"))
		}
		tudo.Acesso, tudo.Itens = r.Acesso, append(tudo.Itens, r.Itens...)
		if r.Proxima == "" {
			return json.Marshal(tudo)
		}
		q.Set("pageToken", r.Proxima)
	}
}

func (c *contaGoogle) explicar(codigo int, b []byte) error {
	var r struct {
		Erro struct {
			Mensagem string `json:"message"`
			Erros    []struct {
				Motivo string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	json.Unmarshal(b, &r)
	log.Print(Tf("Google respondeu %d: %s", codigo, r.Erro.Mensagem))
	switch {
	case codigo == 401:
		c.validade = time.Time{} // entra de novo na próxima
	case codigo == 404:
		log.Print(Tf("a agenda precisa ser compartilhada com %s", c.Email))
		return errors.New(T("falta compartilhar"))
	case codigo == 403 && len(r.Erro.Erros) > 0 && r.Erro.Erros[0].Motivo == "accessNotConfigured":
		return errors.New(T("falta ativar a Calendar API"))
	}
	return errors.New(Tf("Google recusou (%d)", codigo))
}

func lerGoogle(dados []byte, local *time.Location) (evs []Evento, avisos []string) {
	var r respostaGoogle
	if err := json.Unmarshal(dados, &r); err != nil {
		return nil, []string{T("cópia ilegível")}
	}
	for _, bruto := range r.Itens {
		type momento struct {
			Dia  string    `json:"date"`
			Hora time.Time `json:"dateTime"`
		}
		var i struct {
			Summary    string
			Location   string
			Visibility string
			EventType  string
			Start, End momento
			Attendees  []struct {
				Self           bool
				ResponseStatus string
			}
		}
		if err := json.Unmarshal(bruto, &i); err != nil {
			avisos = append(avisos, Tf("compromisso ilegível: %v", err))
			continue
		}
		recusou := false
		for _, a := range i.Attendees {
			recusou = recusou || a.Self && a.ResponseStatus == "declined"
		}
		if recusou || i.EventType == "workingLocation" { // "trabalhando de casa" não é compromisso
			continue
		}
		e := Evento{Titulo: limpar(i.Summary), Local: limpar(i.Location), Inicio: i.Start.Hora.In(local), Fim: i.End.Hora.In(local)}
		if i.Start.Dia != "" {
			var e1, e2 error
			e.DiaTodo = true
			e.Inicio, e1 = time.ParseInLocation("2006-01-02", i.Start.Dia, local)
			e.Fim, e2 = time.ParseInLocation("2006-01-02", i.End.Dia, local)
			if e1 != nil || e2 != nil {
				avisos = append(avisos, Tf("data inválida: %s", i.Start.Dia))
				continue
			}
		}
		e.esconder(i.Visibility)
		if e.Titulo == "" {
			e.Titulo = T("(sem título)")
			if r.Acesso == "freeBusyReader" { // compartilharam só livre/ocupado
				e.Titulo = T("Ocupado")
			}
		}
		evs = append(evs, e)
	}
	return evs, avisos
}
