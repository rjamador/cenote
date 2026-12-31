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
	Found                      string // shown, total
	ReadOne, SeeAll            string // nothing; how many
	NoMemory, BadID            string // ID; what was typed
	BadCommand, BadOption      string // what was typed
	NeedsID                    string
	Memories, Memory, Replaced string

	SearchHint, List, Results     string
	ReplacedBy, Updated           string // ID, age
	EmptyTitle, EmptyHint         string
	NotFound                      string
	ConfirmDelete, ConfirmErase   string // ID
	Trash, TrashTitle, TrashEmpty string // nothing, days, nothing
	Restore, Restored, Erased     string // nothing, ID, ID
	NotInTrash, DaysLeft          string // ID, days
	EmptyTrash, EmptyTrashAsk     string // nothing, how many
	EmptyTrashHow, TrashEmptied   string
	NeedsTrashID                  string
	NeedsFile, FileExists         string // nothing, path
	Exported, Imported            string // how many; added, already here
	ExportedNote                  string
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
	Connect, Center, WholeMap     string
	Views                         string

	TabList, TabGraph, TabStats, TabReview string
	AboutTokens                            string // number

	Connections, NoConnections                       string
	RelReplaces, RelReplacedBy, RelContradicts       string
	RelDependsOn, RelNeededBy, RelRelated            string
	TokensStored, TokensSent, TokensSession, Reads   string
	Saved52, Projects, NoProject, TokensPerDay       string
	Heaviest, MostRead, WrittenBy, Missed, Topics    string
	NoUse, NoMissed, Months                          string
	ProblemSecret, ProblemConflict, ProblemDuplicate string
	ProblemHeavy, ProblemUntagged                    string
	AdviceSecret, AdviceUntagged, AllGood            string

	SetupTitle, SetupIntro, SetupMissing               string
	SetupToggle, SetupAll, SetupApply, SetupCancel     string
	SetupConnected, SetupOutdated                      string
	SetupWillConnect, SetupWillUpdate, SetupWillRemove string
	SetupDone, SetupRemoved                            string // name, path
	SetupUnknown                                       string // ID, valid IDs
	SetupHow, SetupRestart, SetupNothing, SetupNone    string

	UninstallTitle, UninstallNone                        string
	UninstallAgents, UninstallProgram, UninstallMemories string
	UninstallAsk, UninstallHow, UninstallBlocked         string
	UninstallAskMemories, UninstallWord                  string // the word to type; that word
	UninstallProgramDone, UninstallPathDone              string
	UninstallMemoriesDone, UninstallKept, UninstallOther string // nothing, path, path
}

var english = Messages{
	Usage: `one local memory for all your AI agents

Memories:
  cenote                    browse, search and edit them
  cenote search <words>     find the ones that match; "#tag" filters
  cenote read <id>          read one
  cenote trash              see the deleted ones; --empty deletes them for good
  cenote restore <id>       bring one back from the trash

Agents:
  cenote setup              choose which AI clients use your memories
  cenote setup --list       show the clients found here
  cenote setup <client>     connect one without the menu; --remove disconnects it
  cenote mcp                run the MCP server; clients do this on their own

Other:
  cenote export [file]      save a copy of your memories, or move them to another
                            computer; - writes to standard output
  cenote import <file>      add the memories of a copy; the ones you have stay
  cenote uninstall          remove Cenote; it asks before deleting your memories
  cenote version            show the version
  cenote help               show this help

Environment:
  CENOTE_DB                 database file; by default ~/.cenote/memory.db
  CENOTE_LANG               en or es; by default, the language of the system
  VISUAL, EDITOR            the editor for writing memories
`,
	NoResults: "Nothing found.",
	Found:     "%d of %d",
	ReadOne:   "read one", SeeAll: "%d more",
	NoMemory: "there is no memory #%d", BadID: "%q is not the number of a memory",
	BadCommand: "unknown command %q. See: cenote help", BadOption: "unknown option %q. See: cenote help",
	NeedsID:  "say which one: cenote read 12",
	Memories: "memories", Memory: "memory", Replaced: "replaced",
	SearchHint: "Search… or #tag",
	List:       "Recent", Results: "Results",
	ReplacedBy: "replaced by #%d", Updated: "%s ago",
	EmptyTitle:    "The water is still.",
	EmptyHint:     "Press n to write your first memory, or connect your agents:\n\ncenote setup",
	NotFound:      "Nothing down here with those words.",
	ConfirmDelete: "Move #%d to the trash?", ConfirmErase: "Delete #%d for good?",
	Trash: "trash", TrashTitle: "Trash · kept %d days", TrashEmpty: "The trash is empty.",
	Restore: "restore", Restored: "Restored #%d", Erased: "Deleted #%d for good",
	NotInTrash: "#%d is not in the trash", DaysLeft: "%d days left",
	EmptyTrash: "delete all for good", EmptyTrashAsk: "Delete %d memories for good? [y/N]",
	EmptyTrashHow: "nothing was deleted: this has to be confirmed in a terminal, or with --yes", TrashEmptied: "The trash is empty now",
	NeedsTrashID: "say which one: cenote restore 12. The deleted ones are in: cenote trash",
	NeedsFile:    "say which file: cenote import copy.json", FileExists: "%s already exists: choose another name",
	Exported: "%d memories exported", Imported: "%d added, %d already here",
	ExportedNote: "The file is not encrypted: anyone who has it can read your memories.",
	Yes:          "delete", No: "keep",
	Saved: "Saved #%d", Deleted: "#%d is in the trash. Press u to undo", Copied: "Copied",
	Unchanged: "Nothing changed", NoContent: "it needs a title and some content",
	EditorFailed: "Not saved: %v. Your text is in %s",
	Template:     "Title\ntags: \n\n",
	ShowReplaced: "show replaced", HideReplaced: "hide replaced",
	Now:      "now",
	TooSmall: "Make the window a bit larger",
	Move:     "move", Read: "read", Search: "search", New: "new", Edit: "edit",
	Delete: "delete", Copy: "copy", Quit: "quit", Back: "back",
	Scroll: "scroll", Done: "done", Clear: "clear",
	Connect: "connections", Center: "look around", WholeMap: "whole map",
	Views:   "views",
	TabList: "Memories", TabGraph: "Connections", TabStats: "Overview", TabReview: "Review",
	AboutTokens: "≈%s tokens",
	Connections: "Connections", NoConnections: "None yet. Agents connect memories when they save, and those that share uncommon tags connect on their own.",
	RelReplaces: "replaces", RelReplacedBy: "replaced by", RelContradicts: "contradicts",
	RelDependsOn: "depends on", RelNeededBy: "needed by", RelRelated: "related",
	TokensStored: "tokens stored", TokensSent: "tokens sent, 30 days", TokensSession: "tokens per session", Reads: "reads, 30 days",
	Saved52: "Saved each day", Projects: "Projects", NoProject: "(none)", TokensPerDay: "Tokens sent to agents, 30 days",
	Heaviest: "Heaviest to read", MostRead: "Most read, 30 days", WrittenBy: "Written by", Missed: "Searches that found nothing", Topics: "Topics",
	NoUse: "Nothing yet. This fills up as your agents use their memory.", NoMissed: "None in 30 days.",
	Months:        "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec",
	ProblemSecret: "Possible secret", ProblemConflict: "Contradiction", ProblemDuplicate: "Almost the same",
	ProblemHeavy: "Very long", ProblemUntagged: "No tags",
	AdviceSecret: "It looks like a password or a key. Delete it here, also from the trash, and change it where it is used.", AdviceUntagged: "Agents that filter by project will not find it.", AllGood: "Clear water: nothing needs your attention.",

	SetupTitle: "Connect your agents", SetupIntro: "Choose who can use your memories. Nothing changes until you press enter.",
	SetupMissing: "Not found here:",
	SetupToggle:  "choose", SetupAll: "all", SetupApply: "apply", SetupCancel: "cancel",
	SetupConnected: "connected", SetupOutdated: "connected with another command",
	SetupWillConnect: "will be connected", SetupWillUpdate: "will be updated", SetupWillRemove: "will be disconnected",
	SetupDone: "Connected %s", SetupRemoved: "Disconnected %s",
	SetupUnknown: "unknown client %q. Use one of: %s",
	SetupHow:     "say which clients: cenote setup --remove codex",
	SetupRestart: "Restart them to start using your memories.", SetupNothing: "Nothing to change.",
	SetupNone: "No known AI client was found here. You can still name one: see \"cenote help\".",

	UninstallTitle: "Uninstall Cenote", UninstallNone: "none",
	UninstallAgents: "Agents", UninstallProgram: "Program", UninstallMemories: "Memories",
	UninstallAsk:         "Disconnect the agents and delete the program? [y/N]",
	UninstallAskMemories: "Delete your memories too? It cannot be undone. Type %q, or press enter to keep them:",
	UninstallWord:        "delete",
	UninstallHow:         "nothing was deleted: this has to be confirmed in a terminal. To do it without questions: cenote uninstall --yes (keeps your memories; add --delete-memories to delete them too)",
	UninstallBlocked:     "nothing else was deleted. Fix that file, or take cenote out of it, and try again",
	UninstallProgramDone: "Deleted the program", UninstallPathDone: "Cleaned the PATH",
	UninstallMemoriesDone: "Deleted your memories", UninstallKept: "Your memories are still in %s", UninstallOther: "There is another cenote in %s",
}

var spanish = Messages{
	Usage: `una memoria local para todos tus agentes de IA

Memorias:
  cenote                      explorarlas, buscar y editar
  cenote search <palabras>    encontrar las que coinciden; "#etiqueta" filtra
  cenote read <número>        leer una
  cenote trash                ver las borradas; --empty las borra para siempre
  cenote restore <número>     recuperar una de la papelera

Agentes:
  cenote setup                elegir qué clientes de IA usan tus memorias
  cenote setup --list         mostrar los clientes encontrados aquí
  cenote setup <cliente>      conectar uno sin el menú; --remove lo desconecta
  cenote mcp                  iniciar el servidor MCP; los clientes lo hacen solos

Otros:
  cenote export [archivo]     guardar una copia de tus memorias, o llevarlas a otra
                              computadora; - escribe en la salida estándar
  cenote import <archivo>     añadir las memorias de una copia; las tuyas se quedan
  cenote uninstall            quitar cenote; pregunta antes de borrar tus memorias
  cenote version              mostrar la versión
  cenote help                 mostrar esta ayuda

Entorno:
  CENOTE_DB                   archivo de la base de datos; por defecto ~/.cenote/memory.db
  CENOTE_LANG                 en o es; por defecto, el idioma del sistema
  VISUAL, EDITOR              el editor para escribir memorias
`,
	NoResults: "No se encontró nada.",
	Found:     "%d de %d",
	ReadOne:   "leer una", SeeAll: "%d más",
	NoMemory: "no hay ninguna memoria #%d", BadID: "%q no es el número de una memoria",
	BadCommand: "no existe el comando %q. Mira: cenote help", BadOption: "no existe la opción %q. Mira: cenote help",
	NeedsID:  "falta cuál: cenote read 12",
	Memories: "memorias", Memory: "memoria", Replaced: "reemplazadas",
	SearchHint: "Busca… o #etiqueta",
	List:       "Recientes", Results: "Resultados",
	ReplacedBy: "reemplazada por #%d", Updated: "hace %s",
	EmptyTitle:    "El agua está en calma.",
	EmptyHint:     "Pulsa n para escribir tu primera memoria, o conecta tus agentes:\n\ncenote setup",
	NotFound:      "No hay nada aquí abajo con esas palabras.",
	ConfirmDelete: "¿Mover #%d a la papelera?", ConfirmErase: "¿Borrar #%d para siempre?",
	Trash: "papelera", TrashTitle: "Papelera · se guardan %d días", TrashEmpty: "La papelera está vacía.",
	Restore: "recuperar", Restored: "Recuperada #%d", Erased: "Borrada #%d para siempre",
	NotInTrash: "#%d no está en la papelera", DaysLeft: "quedan %d días",
	EmptyTrash: "borrar todas para siempre", EmptyTrashAsk: "¿Borrar %d memorias para siempre? [s/N]",
	EmptyTrashHow: "no se borró nada: hay que confirmarlo en una terminal, o con --yes", TrashEmptied: "La papelera quedó vacía",
	NeedsTrashID: "falta cuál: cenote restore 12. Las borradas están en: cenote trash",
	NeedsFile:    "falta el archivo: cenote import copia.json", FileExists: "%s ya existe: elige otro nombre",
	Exported: "%d memorias exportadas", Imported: "%d añadidas, %d ya estaban",
	ExportedNote: "El archivo no está cifrado: quien lo tenga puede leer tus memorias.",
	Yes:          "borrar", No: "conservar",
	Saved: "Guardada #%d", Deleted: "#%d está en la papelera. Pulsa u para deshacer", Copied: "Copiada",
	Unchanged: "Sin cambios", NoContent: "falta el título o el contenido",
	EditorFailed: "No se guardó: %v. Tu texto está en %s",
	Template:     "Título\ntags: \n\n",
	ShowReplaced: "ver reemplazadas", HideReplaced: "ocultar reemplazadas",
	Now:      "ahora",
	TooSmall: "Agranda un poco la ventana",
	Move:     "mover", Read: "leer", Search: "buscar", New: "nueva", Edit: "editar",
	Delete: "borrar", Copy: "copiar", Quit: "salir", Back: "volver",
	Scroll: "desplazar", Done: "listo", Clear: "limpiar",
	Connect: "conexiones", Center: "ver alrededor", WholeMap: "todo el mapa",
	Views:   "vistas",
	TabList: "Memorias", TabGraph: "Conexiones", TabStats: "Panorama", TabReview: "Revisar",
	AboutTokens: "≈%s tokens",
	Connections: "Conexiones", NoConnections: "Ninguna todavía. Los agentes conectan memorias al guardar, y las que comparten etiquetas poco comunes se conectan solas.",
	RelReplaces: "reemplaza a", RelReplacedBy: "reemplazada por", RelContradicts: "contradice",
	RelDependsOn: "depende de", RelNeededBy: "la necesita", RelRelated: "relacionada",
	TokensStored: "tokens guardados", TokensSent: "tokens enviados, 30 días", TokensSession: "tokens por sesión", Reads: "lecturas, 30 días",
	Saved52: "Guardadas cada día", Projects: "Proyectos", NoProject: "(ninguno)", TokensPerDay: "Tokens enviados a agentes, 30 días",
	Heaviest: "Las que más pesan al leer", MostRead: "Más leídas, 30 días", WrittenBy: "Escritas por", Missed: "Búsquedas sin resultados", Topics: "Temas",
	NoUse: "Nada todavía. Se irá llenando cuando tus agentes usen su memoria.", NoMissed: "Ninguna en 30 días.",
	Months:        "ene feb mar abr may jun jul ago sep oct nov dic",
	ProblemSecret: "Posible secreto", ProblemConflict: "Contradicción", ProblemDuplicate: "Casi iguales",
	ProblemHeavy: "Muy larga", ProblemUntagged: "Sin etiquetas",
	AdviceSecret: "Parece una contraseña o una clave. Bórrala, también de la papelera, y cámbiala donde se use.", AdviceUntagged: "Los agentes que filtran por proyecto no la encontrarán.", AllGood: "Agua clara: nada necesita tu atención.",

	SetupTitle: "Conecta tus agentes", SetupIntro: "Elige quién puede usar tus memorias. Nada cambia hasta que pulses enter.",
	SetupMissing: "No están aquí:",
	SetupToggle:  "elegir", SetupAll: "todos", SetupApply: "aplicar", SetupCancel: "cancelar",
	SetupConnected: "conectado", SetupOutdated: "conectado con otro comando",
	SetupWillConnect: "se conectará", SetupWillUpdate: "se actualizará", SetupWillRemove: "se desconectará",
	SetupDone: "Conectado %s", SetupRemoved: "Desconectado %s",
	SetupUnknown: "cliente desconocido %q. Usa uno de estos: %s",
	SetupHow:     "falta qué clientes: cenote setup --remove codex",
	SetupRestart: "Reinícialos para que empiecen a usar tus memorias.", SetupNothing: "Nada que cambiar.",
	SetupNone: "No se encontró ningún cliente de IA conocido. Aun así puedes nombrar uno: mira \"cenote help\".",

	UninstallTitle: "Desinstalar cenote", UninstallNone: "nada",
	UninstallAgents: "Agentes", UninstallProgram: "Programa", UninstallMemories: "Memorias",
	UninstallAsk:         "¿Desconectar los agentes y borrar el programa? [s/N]",
	UninstallAskMemories: "¿Borrar también tus memorias? No se puede deshacer. Escribe %q, o pulsa enter para conservarlas:",
	UninstallWord:        "borrar",
	UninstallHow:         "no se borró nada: hay que confirmarlo en una terminal. Para hacerlo sin preguntas: cenote uninstall --yes (conserva tus memorias; añade --delete-memories para borrarlas también)",
	UninstallBlocked:     "no se borró nada más. Arregla ese archivo, o quita cenote de él, e inténtalo otra vez",
	UninstallProgramDone: "Programa borrado", UninstallPathDone: "PATH limpio",
	UninstallMemoriesDone: "Memorias borradas", UninstallKept: "Tus memorias siguen en %s", UninstallOther: "Hay otro cenote en %s",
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
