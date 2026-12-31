<div align="center">

<img src="docs/images/cenote.png" width="352" alt="Un cenote en pixel art, cortado por la mitad: selva arriba, un rayo de luz y ofrendas que brillan bajo el agua">

# cenote

**Una memoria local para todos tus agentes de IA, que puedes ver y editar.**

[![CI](https://github.com/rjamador/cenote/actions/workflows/ci.yml/badge.svg)](https://github.com/rjamador/cenote/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![Status](https://img.shields.io/badge/status-early-orange)

[English](README.md) · **Español**

<img src="docs/images/demo.png" width="840" alt="Cenote en una terminal: las memorias recientes a la izquierda y la elegida a la derecha">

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
  Una memoria obsoleta se marca como reemplazada, y solo tú puedes borrar. Lo que
  borras queda 30 días en la papelera.
- **En vivo.** Lo que guarda un agente aparece en tu pantalla en un segundo.

## 📦 Instalar

En macOS y Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/rjamador/cenote/main/install.sh | sh
```

En Windows, en PowerShell:

```powershell
irm https://raw.githubusercontent.com/rjamador/cenote/main/install.ps1 | iex
```

No hace falta nada más. El [script](install.sh) descarga el programa para tu
sistema, lo compara con su suma de verificación, lo pone en una carpeta de tu
usuario y añade esa carpeta a tu `PATH`. Nunca pide la contraseña de
administrador. Para actualizar, ejecuta la misma línea otra vez.

<details>
<summary>Otras formas</summary>

- **A mano:** descarga el archivo para tu sistema desde
  [Releases](https://github.com/rjamador/cenote/releases/latest).
- **Con Go 1.26 o posterior:**
  `go install github.com/rjamador/cenote/cmd/cenote@latest`. Queda en
  `~/go/bin`, que tiene que estar en tu `PATH`.

</details>

<details>
<summary>Desinstalar</summary>

```sh
cenote uninstall
```

Funciona sin red. Primero enseña lo que va a quitar y pregunta; después desconecta
tus agentes, borra el programa y limpia tu `PATH`.

**Tus memorias se quedan** en `~/.cenote/memory.db`, por si vuelves, salvo que
escribas `borrar` cuando pregunte por ellas. Eso no se puede deshacer.

En un script, `cenote uninstall --yes` no pregunta y conserva las memorias; añade
`--delete-memories` para borrarlas también. Si tu terminal no encuentra `cenote`,
[uninstall.sh](uninstall.sh) y [uninstall.ps1](uninstall.ps1) lo buscan.

</details>

## 🤖 Conectar tus agentes

```sh
cenote setup
```

Encuentra los clientes de IA de tu computadora y te deja elegir cuáles pueden
usar tus memorias. Ejecútalo otra vez para añadir o quitar cualquiera.

<p align="center">
  <img src="docs/images/setup.png" width="640" alt="El menú de configuración: los clientes encontrados, cada uno con su archivo de configuración y una marca para elegirlo">
</p>

Conoce Claude Code, Claude Desktop, Codex, Cursor, VS Code, Gemini CLI,
Antigravity, Windsurf y OpenCode. Solo cambia su propia entrada en la
configuración de cada uno, y escribe la ruta completa de `cenote`, para que lo
encuentren aunque no esté en tu `PATH`. En un script, nómbralos:
`cenote setup claude-code codex`.

Cualquier otro cliente que ejecute servidores MCP por stdio puede usar el comando
`cenote mcp`. El servidor explica a los agentes cuándo buscar y cuándo guardar.
La [guía para agentes](docs/agents.md) (en inglés) describe las herramientas y
trae un texto para tu `AGENTS.md` o `CLAUDE.md`, por si necesitan un recordatorio.

## 🚀 Usarlo tú

```sh
cenote                     # explorar, buscar y editar
cenote search <palabras>   # encontrar las que coinciden (diez; --all para el resto)
cenote read <número>       # leer una
cenote trash             # ver las borradas; cenote restore <número> recupera una
cenote help                # todo lo demás
```

<p align="center">
  <img src="docs/images/cli.png" width="640" alt="La salida de cenote search: diez resultados, cada uno con su número, título, antigüedad y etiquetas">
</p>

<p align="center">
  <img src="docs/images/search.png" width="640" alt="Búsqueda de cart: las coincidencias se subrayan y la memoria reemplazada apunta a la nueva">
</p>

| Tecla | Acción |
|:---:|---|
| `↑` `↓` o `j` `k` | Moverse, o desplazar el texto al leer |
| `enter` / `esc` | Leer / volver |
| Rueda del ratón | Desplazar la lista o el texto que está debajo del cursor |
| `1` `2` `3` `4` | Memorias, conexiones, panorama, revisar |
| `c` | Ver con qué se conecta esta memoria |
| `/` | Buscar mientras escribes |
| `n` / `e` | Escribir una memoria / editar esta, en tu `$EDITOR` |
| `d` | Mover a la papelera, después de preguntar |
| `y` | Copiar el texto |
| `u` | Deshacer el último borrado |
| `t` | Ver la papelera, para recuperar (`u`) o borrar para siempre (`d`) |
| `r` | Ver u ocultar las reemplazadas |
| `q` | Salir |

Para seleccionar texto con el ratón, mantén `Fn` en Terminal.app, `Option` en
iTerm2 o `Shift` en casi todas las demás.

### Mira cómo se conectan

<p align="center">
  <img src="docs/images/map.png" width="840" alt="El mapa de conexiones: cada proyecto tiene su forma y su color, y las líneas unen memorias relacionadas">
</p>

Cada memoria es un punto, y cada proyecto tiene su forma y su color. Las líneas
brillantes son enlaces que guardó un agente; las tenues unen memorias que
comparten etiquetas poco comunes. Muévete con las flechas, y pulsa `space` para
ver solo lo que rodea a una memoria.

### Conoce lo que tienes, y lo que cuesta

<p align="center">
  <img src="docs/images/overview.png" width="840" alt="El panorama: totales, un calendario de memorias guardadas, proyectos, tokens enviados cada día y las memorias que más pesan">
</p>

- **Panorama:** lo que guardaste cada día, tus proyectos y temas, cuántos tokens
  reciben los agentes de Cenote, las memorias que más pesan, las más leídas y las
  búsquedas que no encontraron nada. Los tokens son estimaciones (`≈`).
- **Revisar:** posibles secretos, duplicados, memorias muy largas
  y memorias sin etiquetas.

Los colores siguen el fondo de tu terminal, [claro](docs/images/light.png) u oscuro, y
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
está cifrado**. Con `CENOTE_DB` puedes usar otro archivo.

Para hacer una copia, o llevar tus memorias a otra computadora:

```sh
cenote export             # escribe cenote-<fecha>.json aquí
cenote import copia.json  # allí
```

Una copia tiene los textos, etiquetas, fechas, autores y conexiones, pero no la
papelera. Importar nunca cambia el texto de una memoria que ya tienes, y hacerlo
dos veces no duplica nada.

El mismo archivo tiene un registro de lo que los agentes buscaron, leyeron y
guardaron, para el panorama. Nunca sale de tu computadora, y lo que tiene más de
un año se borra.

A los agentes se les pide no guardar secretos, pero nada lo impide.

## 🤝 Contribuir

Lee la [guía para contribuir](CONTRIBUTING.md), el
[código de conducta](CODE_OF_CONDUCT.md). Para entender el proyecto, en inglés:

- [Arquitectura](docs/architecture.md): cómo funciona el programa.
- [Notas de diseño](docs/design.md): por qué es así.
- [Guía del repositorio](docs/repository.md): archivos, comprobaciones y versiones.

## 📄 Licencia

[MIT](LICENSE)
