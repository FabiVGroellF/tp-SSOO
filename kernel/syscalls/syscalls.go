package syscalls

import (
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
)

// Syscalls de Procesos
func INIT_PROC(filepath string, tamanio int) int {
	// Preguntar a memoria si hay espacio para un nuevo proceso
	if globals.MemoriaLibre {
		return utils.CrearPCB()
	}
	return -1
}

func EXIT() {
	// Identificar el proceso que hizo la syscall
	// Avisar a memoria que se finalizo el proceso
}

// Syscalls de Entrada Salida

// Para la utilización de estos módulos existirá la syscall “IO” que recibirá dos parámetros: 
// el nombre de la entrada/salida a usar y la cantidad de milisegundos que deberá usarla.

// Primero se deberá validar que la IO solicitada exista en el sistema, si no existe ninguna IO en el sistema con el nombre solicitado, 
// el proceso se deberá enviar a EXIT. 

// En caso de que si exista al menos una instancia de IO, aun si la misma se encuentre ocupada, 
// el kernel deberá pasar el proceso al estado BLOCKED y agregarlo a la cola de bloqueados por la IO solicitada, 

// en caso de que el kernel tenga una instancia de esta IO libre, deberá enviarle al módulo correspondiente el PID y el tiempo por el cual debe bloquearse. 

// Al momento que se conecte una nueva IO o se reciba el desbloqueo por medio de una de ellas, 
// se deberá verificar si hay proceso encolados para dicha IO y enviarlo a la misma.

// Al momento de recibir un mensaje de una IO se deberá verificar que el mismo sea una confirmación de fin de IO, en caso afirmativo, 
// se deberá validar si hay más procesos esperando realizar dicha IO, 

// en caso de que el mensaje corresponda a una desconexión de la IO, el proceso que estaba ejecutando en dicha IO, se deberá pasar al estado EXIT.


func IO(name string, time int) {
}