package endpoints

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"strconv"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/sinCircular"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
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

	globals.IOsActivas = append(globals.IOsActivas, datosIO)
	globals.ProcesosUsandoIO[datosIO.Nombre] = 0

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("IO registrado correctamente"))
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
	if utils.CpuExiste(datosCPU.Id) {
		http.Error(w, "La CPU ya está registrada", http.StatusConflict)
		return
	}

	globals.CPUsActivas = append(globals.CPUsActivas, datosCPU)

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
		syscalls.Dump_memory(syscallRequest.PID)
	default:
		http.Error(w, "Syscall no reconocida", http.StatusBadRequest)
		return
	}
	
}

//Este endpoint es el de que la io termina por una interrupcion o un kill
func FinalizarIO(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	globals.MutexProcesosUsandoIO.Lock()
	pid := globals.ProcesosUsandoIO[datosIO.Nombre]
	globals.MutexProcesosUsandoIO.Unlock()
	if pid != 0 {
		slog.Debug(fmt.Sprintf("El proceso %d está usando el IO %s, cambiando a EXIT", pid, datosIO.Nombre))
		utils.CambiarProcesoBlockedAExit(pid)
		sinCircular.MandarAExit(pid, -1, true) // Mandar a EXIT el proceso que estaba usando el IO
	}
	utils.DesactivarIO(datosIO)

	slog.Debug(fmt.Sprintf("Finalizando IO: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto))
	w.WriteHeader(http.StatusOK)
}

func TrabajoIOFinalizado(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var trabajoIO globals_structs.TrabajoIOFinalizado
	err := decoder.Decode(&trabajoIO)
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	slog.Info(fmt.Sprintf("## PID: %d finalizó IO y pasa a READY", trabajoIO.PID))

	globals.MutexProcesosEsperandoIO.Lock()
	if len(globals.ProcesosEsperandoIO[trabajoIO.NombreIO]) > 0 {
		ProcesoSiguiente := globals.ProcesosEsperandoIO[trabajoIO.NombreIO][0]
		io, encontrada := utils.BuscarIo(trabajoIO.NombreIO)
		if encontrada {
			url := fmt.Sprintf("http://%s:%d/iniciar_io", io.Ip, io.Puerto)
			body, err := json.Marshal(globals_structs.TrabajoIO{
				PID:    ProcesoSiguiente.PID,
				Tiempo: ProcesoSiguiente.Tiempo,
			})
			if err != nil {
				log.Fatalf("Error al codificar el trabajo de IO: %v", err)
			}
			r := utils_globales.EnviarPostRequest(url, body)
			defer r.Body.Close()

			globals.ProcesosEsperandoIO[trabajoIO.NombreIO] = globals.ProcesosEsperandoIO[trabajoIO.NombreIO][1:]
		} else {
			utils.CambiarProcesoBlockedAExit(ProcesoSiguiente.PID)
		}
	}
	globals.MutexProcesosEsperandoIO.Unlock()

	globals.MutexProcesosUsandoIO.Lock()
	pid := globals.ProcesosUsandoIO[trabajoIO.NombreIO]
	globals.ProcesosUsandoIO[trabajoIO.NombreIO] = 0
	globals.MutexProcesosUsandoIO.Unlock()

	estaBlocked := false
	for i, proceso := range globals.ColaBlocked {
		if proceso.PID == pid {
			globals.MutexBlocked.Lock()
			globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
			globals.MutexBlocked.Unlock()

			pcb := utils.RegistrarCambioEstado(pid, "BLOCKED", "READY")

			globals.MutexReady.Lock()
			globals.ColaReady = append(globals.ColaReady, pcb)
			globals.MutexReady.Unlock()

			globals.CanalColaReady <- 1 // Notificar que hay un nuevo proceso en READY

			estaBlocked = true

			break
		}
	}

	if !estaBlocked {
		globals.MutexSuspBlocked.Lock()
		for i, proceso := range globals.ColaSuspBlocked {
			if proceso.PID == pid {

				
				globals.ColaSuspBlocked = append(globals.ColaSuspBlocked[:i], globals.ColaSuspBlocked[i+1:]...)
				

				pcb := utils.RegistrarCambioEstado(pid, "SUSP.BLOCKED", "SUSP.READY")

				globals.MutexSuspReady.Lock()
				globals.ColaSuspReady = append(globals.ColaSuspReady, pcb)
				globals.MutexSuspReady.Unlock()

				break
			}
		}
		globals.MutexSuspBlocked.Unlock()
	}

	w.WriteHeader(http.StatusOK)
}