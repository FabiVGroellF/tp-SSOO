package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func IniciarIO(w http.ResponseWriter, request *http.Request){
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)
	
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	log.Printf("Datos IO recibidos: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto)
	w.WriteHeader(http.StatusOK)
}




func CrearProceso(path string, tamanio int) {
	// Agregar el nuevo proceso a la lista de procesos activos
	pcb := CrearPCB(path, tamanio)

	globals.ProcesosActivos = append(globals.ProcesosActivos, pcb)

	newVacio(pcb)
	
	// TODO Loggear el nuevo proceso creado
	
}

func CrearPCB(path string, tamanio int) globals.PCB{
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID: globals.PID,
		PC: 0,
		ME: map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},  // TODO: Ver como incrementar las claves
		MT: map[string]float32{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
		CODE: path,
		TAMANIO: tamanio,  
	}
	return pcb
}

func newVacio(pcb globals.PCB) {
	if globals.ColaNew == nil {
		inicializarProceso(pcb) // TODO
	} else {
		// Agregar el nuevo proceso a la cola de NEW
		revisarAlgoritmo(pcb) // TODO en
	}
}

func revisarAlgoritmo(pcb globals.PCB) {
	// Revisar el algoritmo de ingreso a la cola de NEW
	switch globals.KernelConfig.Scheduler_algorithm{
	case "FIFO":
		// FIFO: Se agrega al final de la cola
		globals.ColaNew = append(globals.ColaNew, pcb)
	case "PCP":
		// Proceso mas chico primero: Se ordena de menor a mayor por tamaño de Proceso
		globals.ColaNew = append(globals.ColaNew, pcb)
		sort.Slice(globals.ColaNew, func(i, j int) bool {
			return globals.ColaNew[i].TAMANIO < globals.ColaNew[j].TAMANIO
		})
	default:
		// TODO LOGGEAR ERROR
	}
}

func inicializarProceso(pcb globals.PCB) {
	// Inicializar la cola de NEW TODO: SEMAFOROS
	MemoriaLibre := preguntarMemoria(pcb) // TODO

	if MemoriaLibre {
		cambiarAReady(pcb)
	} else {
		esperarMemoria(pcb)
	}
	// TODO LOGGEAR INICIALIZACION
	
}


// TODO COMPLETAR FUNCION Y MEMORIA
func preguntarMemoria(pcb globals.PCB) bool{
	return true // TODO
}

func cambiarAReady(pcb globals.PCB) {
	// Cambiar el estado del proceso a READY
	pcb.ME["READY"] += 1

	// Agregar el proceso a la cola de READY
	globals.ColaReady = append(globals.ColaReady, pcb)
}

func esperarMemoria(pcb globals.PCB) {
}