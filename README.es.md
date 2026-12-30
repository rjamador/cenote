<div align="center">

# cenote

**Una memoria local para todos tus agentes de IA, que puedes ver y editar.**

[![CI](https://github.com/rjamador/cenote/actions/workflows/ci.yml/badge.svg)](https://github.com/rjamador/cenote/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![Status](https://img.shields.io/badge/status-early-orange)

[English](README.md) · **Español**

<img src="docs/demo.png" width="840" alt="Cenote en una terminal: las memorias recientes a la izquierda y la elegida a la derecha">

</div>

---

Tus agentes lo olvidan todo cuando termina una sesión. Cenote les da un lugar
donde anotar decisiones, causas de errores y preferencias, y donde encontrarlas
después, también desde otro agente. Tú exploras esas mismas memorias en la
terminal.

Un *cenote* es un pozo natural de agua azul profundo. Los mayas dejaban ofrendas
en ellos, y el agua conservó algunas intactas durante siglos.

- **Simple.** Un programa, un archivo SQLite y tres herramientas para agentes.
- **Local.** Sin cuenta, sin red, sin telemetría y sin modelos que descargar.
- **Literal.** Los textos se guardan como se escribieron, nunca resumidos.
- **Nada se pierde por accidente.** Los agentes no pueden borrar ni sobrescribir.
  Una memoria obsoleta se marca como reemplazada, y solo tú puedes borrar.
- **En vivo.** Lo que guarda un agente aparece en tu pantalla en un segundo.

## 📦 Instalar

Con Go 1.26 o posterior:

```sh
go install github.com/rjamador/cenote/cmd/cenote@latest
```

Esto deja `cenote` en `~/go/bin`, salvo que hayas cambiado `GOPATH` o `GOBIN`. Si
tu terminal responde `command not found`, esa carpeta no está en tu `PATH`.
Añádela una sola vez (con bash, usa `~/.bashrc`):

```sh
echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.zshrc
source ~/.zshrc
```

## 🤖 Conectar tus agentes

```sh
claude mcp add --scope user cenote -- cenote mcp    # Claude Code
codex mcp add cenote -- cenote mcp                  # Codex
```

Otros clientes (Cursor, Claude Desktop…) usan esto en su configuración de MCP:

```json
{ "mcpServers": { "cenote": { "command": "cenote", "args": ["mcp"] } } }
```

Si una aplicación no encuentra `cenote`, necesita su ruta completa, que muestra
`which cenote`. El servidor explica a los agentes cuándo buscar y cuándo guardar.
La [guía para agentes](docs/agents.md) (en inglés) describe las herramientas y
trae un texto para tu `AGENTS.md` o `CLAUDE.md`, por si necesitan un recordatorio.

## 🚀 Usarlo tú

```sh
cenote                     # explorar, buscar y editar
cenote search <palabras>   # mostrar las memorias que coinciden
```

<p align="center">
  <img src="docs/search.png" width="640" alt="Búsqueda de cart: las coincidencias se subrayan y la memoria reemplazada apunta a la nueva">
</p>

| Tecla | Acción |
|:---:|---|
| `↑` `↓` o `j` `k` | Moverse, o desplazar el texto al leer |
| `enter` / `esc` | Leer / volver |
| `/` | Buscar mientras escribes |
| `n` / `e` | Escribir una memoria / editar esta, en tu `$EDITOR` |
| `d` | Borrar, después de preguntar |
| `y` | Copiar el texto |
| `r` | Ver u ocultar las reemplazadas |
| `q` | Salir |

Los colores siguen el fondo de tu terminal, [claro](docs/light.png) u oscuro, y
el idioma sigue el de tu sistema: español o inglés.

## 🔎 Cómo busca

El índice de texto de SQLite (FTS5) ordena las memorias según las palabras que
comparten con tu búsqueda; el título y las etiquetas cuentan más. Ignora los
acentos, y conoce los plurales del inglés y los más comunes del español. En un
Apple M5, buscar entre 10 000 memorias de 200 palabras tarda unos 5 ms
(`go test -bench . ./internal/store`).

Busca palabras, no significados: "coche" no encuentra "automóvil". Los agentes lo
compensan en parte probando otras palabras. Más en las
[notas de diseño](docs/design.md) (en inglés).

## 🔒 Tus datos

Todo está en `~/.cenote/memory.db`, que solo tu usuario puede leer y que **no
está cifrado**. Con `CENOTE_DB` puedes usar otro archivo. Para hacer una copia
mientras hay agentes en marcha:

```sh
sqlite3 ~/.cenote/memory.db ".backup memory-backup.db"
```

A los agentes se les pide no guardar secretos, pero nada lo impide.

## 🤝 Contribuir

Lee la [guía para contribuir](CONTRIBUTING.md), el
[código de conducta](CODE_OF_CONDUCT.md) y las [notas de diseño](docs/design.md),
en inglés.

## 📄 Licencia

[MIT](LICENSE)
