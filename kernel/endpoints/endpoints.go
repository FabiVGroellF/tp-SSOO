package endpoints

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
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

	log.Printf("Datos IO recibidos: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto)

	globals.IOsActivas = append(globals.IOsActivas, datosIO)

	w.WriteHeader(http.StatusOK)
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

	// ESTE CODIGO COMENTADO ES PARA PROBAR EL CICLO DE INSTRUCCION

	// env := globals_structs.CicloInstruccionRequest{
	// 	PID: 1, // TODO: Cambiar por el PID del proceso que se va a ejecutar
	// 	PC:  3, // TODO: Cambiar por el PC del proceso que se va a ejecutar
	// }

	// jsonData, err:= json.Marshal(env)
	
	// url := fmt.Sprintf("http://%s:%v/ciclo_instruccion", datosCPU.Ip, datosCPU.Puerto)
	// resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	// if err != nil {
	// 	fmt.Println("error haciendo POST a memoria: %w", err)
    //     return 
    // }
    // defer resp.Body.Close()

	log.Printf("Datos CPU recibidos: ID: %d, IP: %s, Puerto: %d", datosCPU.Id, datosCPU.Ip, datosCPU.Puerto)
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

	log.Printf("Syscall recibida: PID: %d, Tipo: %s, Argumentos: %v", syscallRequest.PID, syscallRequest.NombreSyscall, syscallRequest.Argumentos)

	// switch syscallRequest.NombreSyscall {
	// case "INIC_PROC":
	// 	syscalls.INIT_PROC()
	// case "IO":
	// 	syscalls.IO(syscallRequest.PID, syscallRequest.Argumentos)
	// case "EXIT":
	// 	syscalls.EXIT(syscallRequest.PID)
	// case "DUMP_MEMORY":
	// 	syscalls.Dump_memory()
	// default:
	// 	http.Error(w, "Syscall no reconocida", http.StatusBadRequest)
	// 	return
	// }
	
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
	pid := globals.ProcesosUsandoIO[datosIO.Nombre]
	if pid != 0 {
		log.Printf("El proceso %d está usando el IO %s, cambiando a EXIT", pid, datosIO.Nombre)
		utils.CambiarProcesoBlockedAExit(pid) 
	}
	utils.DesactivarIO(datosIO)

	log.Printf("Finalizando IO: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto)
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

	if globals.ProcesosEsperandoIO[trabajoIO.NombreIO] != nil {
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

	w.WriteHeader(http.StatusOK)
}