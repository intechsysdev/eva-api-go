package handler_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intechsysdev/eva-api-go/internal/config"
	"github.com/intechsysdev/eva-api-go/internal/handler"
	"github.com/intechsysdev/eva-api-go/internal/router"
	"github.com/intechsysdev/eva-api-go/internal/service"
)

// apiEva simula el API de EVA (NewVersion) y guarda lo que recibe.
type apiEva struct {
	server *httptest.Server
	mu     sync.Mutex
	body   []byte
	path   string
	ctype  string
	hits   int
	status int
}

func nuevaApiEva(t *testing.T, status int) *apiEva {
	a := &apiEva{status: status}
	a.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		a.mu.Lock()
		a.body, a.path, a.ctype = b, r.URL.Path, r.Header.Get("Content-Type")
		a.hits++
		a.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(a.status)
		_, _ = w.Write([]byte("respuesta-eva"))
	}))
	t.Cleanup(a.server.Close)
	return a
}

func servidor(t *testing.T, cfg config.CallbackConfig) *httptest.Server {
	if cfg.Path == "" {
		cfg.Path = "/api/WhatsApp/callback"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.MaxBodyBytes == 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cb := handler.NewCallbackHandler(service.NewCallbackForwarder(cfg, logger), cfg, logger)
	srv := httptest.NewServer(router.New(logger, handler.NewHealthHandler(), handler.NewBridgeHandler(nil), cb))
	t.Cleanup(srv.Close)
	return srv
}

func post(t *testing.T, url, body string) (*http.Response, string) {
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// Payload real de Gupshup (respuesta de botón), con espacios y orden propios.
const payloadGupshup = `{"app":"EVAMobile","timestamp":1733200000000,"version":2,"type":"message",
 "payload":{"id":"ABEGV","source":"573001234567","type":"quick_reply",
  "payload":{"text":"Autorizo","type":"button"},
  "sender":{"phone":"573001234567","name":"Cliente Ñandú","country_code":"57","dial_code":"3001234567"}}}`

func TestReenviaElMismoPayloadALaMismaRuta(t *testing.T) {
	eva := nuevaApiEva(t, http.StatusOK)
	srv := servidor(t, config.CallbackConfig{DefaultURL: eva.server.URL})

	resp, cuerpo := post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup)

	if resp.StatusCode != http.StatusOK || cuerpo != "respuesta-eva" {
		t.Fatalf("respuesta a Gupshup = %d %q; se esperaba la del API de EVA", resp.StatusCode, cuerpo)
	}
	if string(eva.body) != payloadGupshup {
		t.Fatalf("el payload cambió en el camino:\n%s", eva.body)
	}
	if eva.path != "/api/WhatsApp/callback" || eva.ctype != "application/json" {
		t.Fatalf("llegó a %q con Content-Type %q", eva.path, eva.ctype)
	}
}

func TestEnrutaPorIndicativoDelPais(t *testing.T) {
	colombia := nuevaApiEva(t, http.StatusOK)
	peru := nuevaApiEva(t, http.StatusOK)
	srv := servidor(t, config.CallbackConfig{
		DefaultURL: colombia.server.URL,
		Routes:     config.ParseRoutes("51=" + peru.server.URL + "/ ; 593=http://no-usado"),
	})

	// Indicativo como número y dentro de payload.payload.sender (otra forma de Gupshup).
	post(t, srv.URL+"/api/whatsapp/callback", `{"payload":{"payload":{"sender":{"country_code":51}}}}`)
	if peru.hits != 1 || colombia.hits != 0 {
		t.Fatalf("Perú recibió %d y Colombia %d; se esperaba solo Perú", peru.hits, colombia.hits)
	}

	post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup)
	if colombia.hits != 1 {
		t.Fatalf("el indicativo 57 sin ruta propia debía ir al destino por defecto")
	}
}

func TestDevuelveElErrorDelApiDeEva(t *testing.T) {
	eva := nuevaApiEva(t, http.StatusBadRequest)
	srv := servidor(t, config.CallbackConfig{DefaultURL: eva.server.URL})

	resp, _ := post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d; se esperaba el 400 del API de EVA", resp.StatusCode)
	}
}

func TestApiDeEvaCaido(t *testing.T) {
	eva := nuevaApiEva(t, http.StatusOK)
	url := eva.server.URL
	eva.server.Close()
	srv := servidor(t, config.CallbackConfig{DefaultURL: url})

	resp, _ := post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup)
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d; se esperaba 502 para que Gupshup reintente", resp.StatusCode)
	}
}

func TestSinDestinoRespondeOk(t *testing.T) {
	srv := servidor(t, config.CallbackConfig{Routes: config.ParseRoutes("51=http://peru")})

	resp, cuerpo := post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup)
	if resp.StatusCode != http.StatusOK || !strings.Contains(cuerpo, "no hay API de EVA") {
		t.Fatalf("status = %d %q; se esperaba 200 con el motivo", resp.StatusCode, cuerpo)
	}
}

func TestToken(t *testing.T) {
	eva := nuevaApiEva(t, http.StatusOK)
	srv := servidor(t, config.CallbackConfig{DefaultURL: eva.server.URL, Token: "secreto"})

	if resp, _ := post(t, srv.URL+"/api/WhatsApp/callback", payloadGupshup); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin token: status = %d; se esperaba 401", resp.StatusCode)
	}
	if resp, _ := post(t, srv.URL+"/api/WhatsApp/callback?token=secreto", payloadGupshup); resp.StatusCode != http.StatusOK {
		t.Fatalf("con token: status = %d", resp.StatusCode)
	}
	if eva.hits != 1 {
		t.Fatalf("el API de EVA recibió %d callbacks; se esperaba 1", eva.hits)
	}
}

func TestVerificacionDeLaUrl(t *testing.T) {
	eva := nuevaApiEva(t, http.StatusBadRequest)
	srv := servidor(t, config.CallbackConfig{DefaultURL: eva.server.URL})

	if resp, err := http.Get(srv.URL + "/api/WhatsApp/callback"); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET de verificación debía responder 200")
	}
	if resp, _ := post(t, srv.URL+"/api/WhatsApp/callback", "  "); resp.StatusCode != http.StatusOK {
		t.Fatalf("POST vacío debía responder 200 sin reenviar")
	}
	if eva.hits != 0 {
		t.Fatalf("la verificación no debía llegar al API de EVA")
	}
}
