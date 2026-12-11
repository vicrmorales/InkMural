package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Um Google de mentira, que confere a assinatura e o pedido como o verdadeiro faria.
func TestGoogle(t *testing.T) {
	chave, _ := rsa.GenerateKey(rand.Reader, 2048)
	entradas, codigo, motivo := 0, 200, ""
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			entradas++
			p := strings.Split(r.FormValue("assertion"), ".")
			ass, _ := base64.RawURLEncoding.DecodeString(p[2])
			h := sha256.Sum256([]byte(p[0] + "." + p[1]))
			var c struct {
				Iss, Aud, Scope string
				Iat, Exp        int64
			}
			b, _ := base64.RawURLEncoding.DecodeString(p[1])
			json.Unmarshal(b, &c)
			if rsa.VerifyPKCS1v15(&chave.PublicKey, crypto.SHA256, h[:], ass) != nil || c.Iss != "kindle@x.iam.gserviceaccount.com" ||
				c.Aud != s.URL+"/token" || c.Exp-c.Iat != 3600 || !strings.HasSuffix(c.Scope, "calendar.events.readonly") ||
				r.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
				w.WriteHeader(400)
				fmt.Fprint(w, `{"error":"invalid_grant","error_description":"Invalid JWT Signature."}`)
				return
			}
			fmt.Fprint(w, `{"access_token":"abc","expires_in":3599,"token_type":"Bearer"}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer abc" || r.FormValue("singleEvents") != "true" {
			t.Error("pedido errado", r.URL, r.Header)
		}
		if codigo != 200 {
			w.WriteHeader(codigo)
			fmt.Fprintf(w, `{"error":{"code":%d,"message":"x","errors":[{"reason":"%s"}]}}`, codigo, motivo)
			return
		}
		if r.URL.EscapedPath() == "/calendars/pt.brazilian%23holiday@group.v.calendar.google.com/events" {
			fmt.Fprint(w, `{"accessRole":"reader","items":[{"summary":"Natal","start":{"date":"2026-12-25"},"end":{"date":"2026-12-26"}}]}`)
			return
		}
		if r.URL.Path != "/calendars/ana@gmail.com/events" {
			t.Error("agenda errada", r.URL.EscapedPath())
		}
		if r.FormValue("pageToken") == "" {
			fmt.Fprint(w, `{"accessRole":"reader","nextPageToken":"p 2","items":[
				{"summary":"🦷 Dentista","location":"Centro","start":{"dateTime":"2026-12-09T17:00:00Z"},"end":{"dateTime":"2026-12-09T15:00:00-03:00"}},
				{"summary":"Recusei","start":{"dateTime":"2026-12-09T17:00:00Z"},"end":{"dateTime":"2026-12-09T18:00:00Z"},"attendees":[{"self":true,"responseStatus":"declined"}]},
				{"summary":"Casa","eventType":"workingLocation","start":{"date":"2026-12-09"},"end":{"date":"2026-12-10"}}]}`)
		} else if r.FormValue("pageToken") == "p 2" {
			fmt.Fprint(w, `{"accessRole":"reader","items":[
				{"visibility":"private","start":{"dateTime":"2026-12-10T09:00:00-03:00"},"end":{"dateTime":"2026-12-10T10:00:00-03:00"}},
				{"summary":"Viagem","start":{"date":"2026-12-20"},"end":{"date":"2026-12-25"}}]}`)
		}
	}))
	defer s.Close()
	defer func(a string) { apiGoogle = a }(apiGoogle)
	apiGoogle = s.URL

	pasta := t.TempDir()
	if _, err := abrirGoogle(pasta); err == nil || !strings.Contains(err.Error(), "falta o arquivo") {
		t.Error(err)
	}
	os.WriteFile(filepath.Join(pasta, "a.json"), []byte(`{"installed":{}}`), 0o644)
	if _, err := abrirGoogle(pasta); err == nil || !strings.Contains(err.Error(), "não é a chave") {
		t.Error(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(chave)
	b, _ := json.Marshal(map[string]string{"type": "service_account", "client_email": "kindle@x.iam.gserviceaccount.com", "token_uri": s.URL + "/token",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))})
	os.WriteFile(filepath.Join(pasta, "casa-123.json"), b, 0o644)
	g, err := abrirGoogle(pasta)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := lerConfig(strings.NewReader("Ana = Ana@gmail.com\nFeriados = pt.brazilian#holiday@group.v.calendar.google.com"))
	if err != nil {
		t.Fatal(err)
	}
	var saida bytes.Buffer
	log.SetOutput(&saida)
	defer log.SetOutput(os.Stderr)
	c := &casa{cfg: cfg, google: g, cache: t.TempDir()}
	quer := "09/12 14:00-09/12 15:00 Dentista Centro|10/12 09:00-10/12 10:00 Compromisso particular |20/12 00:00-25/12 00:00 Viagem |25/12 00:00-26/12 00:00 Natal "
	passo := func(nome, aviso string) {
		t.Helper()
		c.atualizar()
		var l []string
		for _, e := range c.evs {
			l = append(l, e.Inicio.Format("02/01 15:04")+"-"+e.Fim.Format("02/01 15:04")+" "+e.Titulo+" "+e.Local)
		}
		if strings.Join(l, "|") != quer || !strings.HasPrefix(c.aviso, aviso) || (aviso == "") != (c.aviso == "") {
			t.Errorf("%s: aviso %q\n tem  %s\n quer %s", nome, c.aviso, strings.Join(l, "|"), quer)
		}
	}
	passo("normal", "")
	passo("aproveita o acesso", "")
	if entradas != 1 {
		t.Errorf("entrou %d vezes", entradas)
	}
	g.validade = time.Time{}
	passo("acesso vencido renova", "")
	codigo = 404
	passo("parou de compartilhar", "Ana parou em ")
	if !strings.Contains(saida.String(), "compartilhada com kindle@x.iam") {
		t.Error("o log não diz com quem compartilhar")
	}
	c.cache, quer = t.TempDir(), ""
	passo("nunca compartilhou", "Ana: falta compartilhar")
	codigo, motivo = 403, "accessNotConfigured"
	passo("API desligada", "Ana: falta ativar a Calendar API")
	codigo, g.validade = 200, time.Time{}
	g.chave, _ = rsa.GenerateKey(rand.Reader, 2048)
	passo("chave apagada no Google", "Ana: chave do Google recusada")
	s.Close()
	passo("sem rede", "Ana: sem conexão")
	if strings.Contains(saida.String(), "PRIVATE") || strings.Contains(saida.String(), "Bearer") {
		t.Error("segredo no log")
	}
	if evs, _ := lerGoogle([]byte(`{"accessRole":"freeBusyReader","items":[{"start":{"date":"2026-12-25"},"end":{"date":"2026-12-26"}}]}`), sp); evs[0].Titulo != "Ocupado" {
		t.Error(evs)
	}
}
