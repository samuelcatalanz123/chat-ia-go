# Chat con IA (Go + Ollama)

Una página web para chatear con una **Inteligencia Artificial que corre en tu
propia computadora** (gratis, sin internet, sin claves de API). El servidor está
hecho en **Go** y la IA la ejecuta **[Ollama](https://ollama.com)**.

## Cómo funciona

```
Navegador  ──(tu pregunta, con fetch)──►  Servidor Go  ──►  Ollama (IA) 🤖
Navegador  ◄──(la respuesta, en JSON)───  Servidor Go  ◄──  Ollama (IA)
```

- La página manda tu pregunta al servidor Go con `fetch` (JavaScript).
- El servidor Go se la pasa a la IA (Ollama) por su API HTTP y devuelve la
  respuesta en JSON.

## Requisitos

1. Instalar Ollama: https://ollama.com (en Mac: `brew install ollama`).
2. Arrancar Ollama y descargar el modelo:
   ```bash
   brew services start ollama      # o: ollama serve
   ollama pull llama3.2:1b
   ```

## Uso

```bash
go run .
```

Abre **http://localhost:8080** y escribe tus preguntas. Funciona también desde
el navegador de un teléfono que esté en la misma red (usando la IP de tu Mac).

## Estructura

```
main.go                 arranque del servidor web
internal/ia/            habla con la IA (Ollama) + pruebas (con un servidor falso)
internal/web/           la página, el chat y la ruta /ask
```

## Pruebas

```bash
go test ./...
```

La prueba del paquete `ia` usa un servidor "de mentira" (`httptest`) que imita a
la IA, así que **no necesita Ollama** para pasar.

## Stack

Go (net/http, html/template, go:embed) · JavaScript (`fetch`) ·
Ollama (modelo `llama3.2:1b`).
