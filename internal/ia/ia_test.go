package ia

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAsk usa un servidor "de mentira" que imita a la IA, así probamos Ask
// sin necesidad de tener Ollama encendido.
func TestAsk(t *testing.T) {
	servidorFalso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"response":"  hola desde la IA  "}`))
	}))
	defer servidorFalso.Close()

	original := Endpoint
	Endpoint = servidorFalso.URL
	defer func() { Endpoint = original }()

	got, err := Ask("hola")
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	if got != "hola desde la IA" {
		t.Errorf("respuesta = %q, esperaba 'hola desde la IA' (sin espacios)", got)
	}
}
