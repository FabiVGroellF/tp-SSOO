package syscalls

import (
	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
)

// Syscalls de Procesos
func INIT_PROC(filepath string, tamanio int) {
	utils.CrearPCB(filepath, tamanio)
}

func EXIT() {
	// Identificar el proceso que hizo la syscall
	// Avisar a memoria que se finalizo el proceso
}

// Syscalls de Entrada Salida


//TODO IO Y DUMP BLOQUEAN
func IO(name string, time int) {
	// VALIDAR IO EN LA LISTA QUE EXISTA
	// Enviar a la IO correspondiente
	// DESALOJAR CPU Y PROCESO
	// AVISAR QUE EL SIGUIENTE CICLO NO SE EJECUTARA
}
// Para la utilización de estos módulos existirá la syscall “IO” que recibirá dos parámetros: 
// el nombre de la entrada/salida a usar y la cantidad de milisegundos que deberá usarla.

// milis := trabajo.Tiempo.Milliseconds()
/* type TrabajoIO struct {
    PID    int   `json:"pid"`
    Tiempo int64 `json:"tiempo"` // milisegundos
} */

/* trabajo := TrabajoIO{
    PID: 123,
    Tiempo: duracion.Milliseconds(),
} */

func Dump_memory() {
	// Enviar un mensaje a memoria para que realice un dump de la memoria
	//utils_globales.EnviarMensaje(utils.GetIpMemoria(), utils.GetPuertoMemoria(), "Dump de memoria solicitado")
}