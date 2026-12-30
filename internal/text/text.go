// Package text holds every message that people see, in English and Spanish.
// What agents read is always in English and lives in package mcpserver.
package text

import (
	"os"
	"strings"
)

// Messages is every text that the program shows, in one language.
type Messages struct {
	Usage                      string
	NoResults                  string
	Memories, Memory, Replaced string

	SearchHint, List, Results     string
	ReplacedBy, Updated           string // ID, age
	EmptyTitle, EmptyHint         string
	NotFound                      string
	ConfirmDelete                 string // ID
	Yes, No                       string
	Saved, Deleted, Copied        string // ID, ID, nothing
	Unchanged, NoContent          string
	EditorFailed                  string // error, path of the draft
	Template                      string
	ShowReplaced, HideReplaced    string
	Now                           string
	TooSmall                      string
	Move, Read, Search, New, Edit string
	Delete, Copy, Quit, Back      string
	Scroll, Done, Clear           string
}

var english = Messages{
	Usage: `cenote: one local memory for all your AI agents

Usage:
  cenote                   browse, search and edit your memories
  cenote search <words>    print the memories that match ("#tag" filters)
  cenote mcp               run the MCP server, for agents (stdio)
  cenote version           show the version

Environment:
  CENOTE_DB      database file (default: ~/.cenote/memory.db)
  CENOTE_LANG    en or es (default: the language of the system)
  VISUAL, EDITOR the editor for writing memories
`,
	NoResults: "Nothing found.",
	Memories:  "memories", Memory: "memory", Replaced: "replaced",
	SearchHint: "Search… or #tag",
	List:       "Recent", Results: "Results",
	ReplacedBy: "replaced by #%d", Updated: "%s ago",
	EmptyTitle:    "The water is still.",
	EmptyHint:     "Press n to write your first memory, or connect an agent:\n\nclaude mcp add --scope user cenote -- cenote mcp",
	NotFound:      "Nothing down here with those words.",
	ConfirmDelete: "Delete #%d for good?",
	Yes:           "delete", No: "keep",
	Saved: "Saved #%d", Deleted: "Deleted #%d", Copied: "Copied",
	Unchanged: "Nothing changed", NoContent: "it needs a title and some content",
	EditorFailed: "Not saved: %v. Your text is in %s",
	Template:     "Title\ntags: \n\n",
	ShowReplaced: "show replaced", HideReplaced: "hide replaced",
	Now:      "now",
	TooSmall: "Make the window a bit larger",
	Move:     "move", Read: "read", Search: "search", New: "new", Edit: "edit",
	Delete: "delete", Copy: "copy", Quit: "quit", Back: "back",
	Scroll: "scroll", Done: "done", Clear: "clear",
}

var spanish = Messages{
	Usage: `cenote: una memoria local para todos tus agentes de IA

Uso:
  cenote                      explorar, buscar y editar tus memorias
  cenote search <palabras>    mostrar las memorias que coinciden ("#etiqueta" filtra)
  cenote mcp                  iniciar el servidor MCP, para agentes (stdio)
  cenote version              mostrar la versión

Variables de entorno:
  CENOTE_DB      archivo de la base de datos (por defecto: ~/.cenote/memory.db)
  CENOTE_LANG    en o es (por defecto: el idioma del sistema)
  VISUAL, EDITOR el editor para escribir memorias
`,
	NoResults: "No se encontró nada.",
	Memories:  "memorias", Memory: "memoria", Replaced: "reemplazadas",
	SearchHint: "Busca… o #etiqueta",
	List:       "Recientes", Results: "Resultados",
	ReplacedBy: "reemplazada por #%d", Updated: "hace %s",
	EmptyTitle:    "El agua está en calma.",
	EmptyHint:     "Pulsa n para escribir tu primera memoria, o conecta un agente:\n\nclaude mcp add --scope user cenote -- cenote mcp",
	NotFound:      "No hay nada aquí abajo con esas palabras.",
	ConfirmDelete: "¿Borrar #%d para siempre?",
	Yes:           "borrar", No: "conservar",
	Saved: "Guardada #%d", Deleted: "Borrada #%d", Copied: "Copiada",
	Unchanged: "Sin cambios", NoContent: "falta el título o el contenido",
	EditorFailed: "No se guardó: %v. Tu texto está en %s",
	Template:     "Título\ntags: \n\n",
	ShowReplaced: "ver reemplazadas", HideReplaced: "ocultar reemplazadas",
	Now:      "ahora",
	TooSmall: "Agranda un poco la ventana",
	Move:     "mover", Read: "leer", Search: "buscar", New: "nueva", Edit: "editar",
	Delete: "borrar", Copy: "copiar", Quit: "salir", Back: "volver",
	Scroll: "desplazar", Done: "listo", Clear: "limpiar",
}

// For returns the messages in the language of a locale such as "es_MX.UTF-8".
// English is the default.
func For(locale string) *Messages {
	if strings.HasPrefix(strings.ToLower(locale), "es") {
		return &spanish
	}
	return &english
}

// Locale returns the language that the environment asks for.
func Locale() string {
	for _, name := range []string{"CENOTE_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}
