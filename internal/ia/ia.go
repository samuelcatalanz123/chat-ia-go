// Package ia habla con la IA local (Ollama).
package ia

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
)

// Modelo es el modelo de IA que usamos (descargado con: ollama pull llama3.2:1b).
const Modelo = "llama3.2:1b"

// Endpoint es la dirección de la IA. Es una variable para poder cambiarla en las pruebas.
var Endpoint = "http://localhost:11434/api/generate"

// peticion es lo que le ENVIAMOS a la IA (se convierte a JSON).
type peticion struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// respuesta es lo que la IA nos DEVUELVE (leemos el campo "response").
type respuesta struct {
	Response string `json:"response"`
}

// Ask envía la pregunta a la IA y devuelve su respuesta en texto.
func Ask(prompt string) (string, error) {
	cuerpo, err := json.Marshal(peticion{Model: Modelo, Prompt: prompt, Stream: false})
	if err != nil {
		return "", err
	}
	resp, err := http.Post(Endpoint, "application/json", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var r respuesta
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	return strings.TrimSpace(r.Response), nil
}
