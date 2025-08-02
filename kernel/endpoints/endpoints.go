package endpoints

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func RegistrarIO(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	slog.Debug(fmt.Sprintf("Datos IO recibidos: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto))

	globals.MutexIOs.Lock()
	globals.IOsActivas = append(globals.IOsActivas, datosIO)
	globals.MutexIOs.Unlock()

	if len(globals.IOsActivas) > 1 {
		globals.ProcesosUsandoIO[datosIO.Puerto] = 0
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("IO registrado correctamente"))
}

func ConectarCPU(w http.ResponseWriter, request *http.Request){
	// Leer el cuerpo de la solicitud
	globals.MutexCpusActivas.Lock()
	defer globals.MutexCpusActivas.Unlock()
	decoder := json.NewDecoder(request.Body)
	var datosCPU globals_structs.DatosCPU
	err := decoder.Decode(&datosCPU)
	
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	if utils.CpuExiste(datosCPU.Id) {
		http.Error(w, "La CPU ya está registrada", http.StatusConflict)
		return
	}

	globals.CPUsActivas = append(globals.CPUsActivas, datosCPU)

	globals.MutexesCPU[datosCPU.Id] = &sync.Mutex{} // Inicializar el mutex para esta CPU

	slog.Debug(fmt.Sprintf("Datos CPU recibidos: ID: %d, IP: %s, Puerto: %d", datosCPU.Id, datosCPU.Ip, datosCPU.Puerto))
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("CPU registrada correctamente"))
}

func Syscalls(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var syscallRequest globals_structs.SyscallRequest
	err := decoder.Decode(&syscallRequest)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	slog.Info(fmt.Sprintf("Syscall recibida: PID: %d, Tipo: %s, Argumentos: %v", syscallRequest.PID, syscallRequest.NombreSyscall, syscallRequest.Argumentos))

	switch syscallRequest.NombreSyscall {
	case "INIT_PROC":
		tamaño, err := strconv.Atoi(syscallRequest.Argumentos[1])
		if err != nil {
			http.Error(w, "Error al convertir el argumento a entero", http.StatusBadRequest)
			return
		}
		syscalls.INIT_PROC(syscallRequest.Argumentos[0], tamaño)
	case "IO":
		tiempo, err := strconv.Atoi(syscallRequest.Argumentos[1])
		if err != nil {
			http.Error(w, "Error al convertir el argumento a entero", http.StatusBadRequest)
			return
		}
		syscalls.IO(syscallRequest.Argumentos[0], tiempo, syscallRequest.CpuId, syscallRequest.PID)
	case "EXIT":
		syscalls.EXIT(syscallRequest.PID, syscallRequest.CpuId, false)
	case "DUMP_MEMORY":
		syscalls.Dump_memory(syscallRequest.PID, syscallRequest.CpuId)
	default:
		http.Error(w, "Syscall no reconocida", http.StatusBadRequest)
		return
	}
	
}

//Este endpoint es el de que la io termina por una interrupcion o un kill
func FinalizarIO(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	globals.MutexIOs.Lock()
	defer globals.MutexIOs.Unlock()
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	//globals.MutexProcesosUsandoIO.Lock()
	pid := globals.ProcesosUsandoIO[datosIO.Puerto]
	//globals.MutexProcesosUsandoIO.Unlock()
	if pid != 0 {
		slog.Debug(fmt.Sprintf("El proceso %d está usando el IO %s, cambiando a EXIT", pid, datosIO.Nombre))
		utils.CambiarProcesoBlockedAExit(pid)
		syscalls.EXIT(pid, -1, true) // Llamar a EXIT para el proceso que estaba usando el IO
	}
	utils.DesactivarIO(datosIO)
	// TODO ESPERANDO IO

	slog.Debug(fmt.Sprintf("Finalizando IO: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto))
	w.WriteHeader(http.StatusOK)
}

func TrabajoIOFinalizado(w http.ResponseWriter, request *http.Request) {
    globals.MutexIOs.Lock()

    // Parse request
    decoder := json.NewDecoder(request.Body)
    var trabajoIO globals_structs.TrabajoIOFinalizado
    err := decoder.Decode(&trabajoIO)
    if err != nil {
        http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
        return
    }

	globals.MutexBlockedControl.Lock()
	globals.CanalesBlockedControl[trabajoIO.PID].StopChan <- true // Stop the blocked control for this PID
	globals.MutexBlockedControl.Unlock()

    // Mark IO as not occupied and clear process using it
    utils.MarkIOAsUnoccupied(trabajoIO.PuertoIO)
    globals.ProcesosUsandoIO[trabajoIO.PuertoIO] = 0

	slog.Info(fmt.Sprintf("## PID: %d finalizó IO", trabajoIO.PID))

    // Process next job in queue if any
    utils.ProcessNextJobInQueue(trabajoIO.NombreIO, trabajoIO.PuertoIO)
	globals.MutexIOs.Unlock()
    
    // Move the finished process to the appropriate READY queue
    utils.MoveProcessToReady(trabajoIO.PID)

	slog.Info(fmt.Sprintf("## PID: %d - ENVIANDO FIN POR HTTP", trabajoIO.PID))
    w.WriteHeader(http.StatusOK)
}

