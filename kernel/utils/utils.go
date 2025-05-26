package utils

import (
	"encoding/json"
	"log"
	"net/http"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"

)

func IniciarIO(w http.ResponseWriter, request *http.Request) {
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

func CrearPCB() int {
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID:    globals.PID,
		PC:     0,
		Estado: "NEW",
		ME:     map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0}, // TODO: Ver como incrementar las claves
		MT:     map[string]int{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
	}
	globals.Procesos[pcb.PID] = pcb
	globals.ColaNew = append(globals.ColaNew, pcb.PID)
	// Notifico de forma indirecta que llego un nuevo proceso, metiendolo en la cola de NEW
	return pcb.PID
}

func cpuExiste(id int) bool {
    for _, cpu := range globals.CPUsActivas {
        if cpu.Id == id {
            return true
        }
    }
    return false
}

func ConectarCPU(w http.ResponseWriter, request *http.Request){
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosCPU globals_structs.DatosCPU
	err := decoder.Decode(&datosCPU)
	
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	if cpuExiste(datosCPU.Id) {
		http.Error(w, "La CPU ya está registrada", http.StatusConflict)
		return
	}

	globals.CPUsActivas = append(globals.CPUsActivas, datosCPU)

	log.Printf("Datos CPU recibidos: ID: %d, IP: %s, Puerto: %d", datosCPU.Id, datosCPU.Ip, datosCPU.Puerto)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("CPU registrada correctamente"))
}
