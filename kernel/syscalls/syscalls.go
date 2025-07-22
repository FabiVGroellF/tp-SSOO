package syscalls

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

// Syscalls de Procesos
func INIT_PROC(filepath string, tamanio int) {
	utils.CrearPCB(filepath, tamanio)
}

func EXIT(pid int, cpuId int, estaBloqueado bool) {
	// Identificar el proceso que hizo la syscall
	// Avisar a memoria que se finalizo el proceso
	pcb := utils.RegistrarCambioEstado(pid, "EXEC", "EXIT")
	if !estaBloqueado {
		utils.LiberarCpu(cpuId)
	}
	utils.FinalizarProceso(pcb)
	globals.MutexSuspReady.Lock()
	if len(globals.ColaSuspReady) > 0 {
		globals.MutexReady.Lock()
		globals.ColaReady = append(globals.ColaReady, globals.ColaSuspReady[0])
		globals.MutexReady.Unlock()
		globals.ColaSuspReady = globals.ColaSuspReady[1:]
		globals.MutexSuspReady.Unlock()
	} else {
		globals.CanalColaReady <- 1
		globals.MutexSuspReady.Unlock()
	}

	slog.Info(fmt.Sprintf("## PID: %d - Métricas de estado: NEW %d %d, READY %d %d, EXEC %d %d, BLOCKED %d %d, SUSP.READY %d %d, SUSP.BLOCKED %d %d", 
	pid, pcb.ME["NEW"], pcb.MT["NEW"], 
	pcb.ME["READY"], pcb.MT["READY"], 
	pcb.ME["EXEC"], pcb.MT["EXEC"], 
	pcb.ME["BLOCKED"], pcb.MT["BLOCKED"], 
	pcb.ME["SUSP. READY"], pcb.MT["SUSP. READY"], 
	pcb.ME["SUSP. BLOCKED"], pcb.MT["SUSP. BLOCKED"]))

	globals.CanalProcesoFinalizado <- true

	slog.Info(fmt.Sprintf("## PID: %d - Finaliza el proceso", pid))

}

// Syscalls de Entrada Salida

func IO(name string, time int, cpuId int, pid int) {
	globals.MutexIOs.Lock()
	defer globals.MutexIOs.Unlock()
	// globals.MutexIOsActivas.Lock()
	// defer globals.MutexIOsActivas.Unlock()

	ioEncontrado := false
    var ioDevice globals_structs.DatosIO
    
    for _, io := range globals.IOsActivas {
		if io.Nombre == name {
            ioEncontrado = true
			if !io.Ocupado {
				ioDevice = io
				break
			}
			ioDevice = io
        }
    }

	if !ioEncontrado {
        slog.Error(fmt.Sprintf("## PID: %d - Error: No existe un IO con el nombre %s", pid, name))
        EXIT(pid, cpuId, false)
        return
    }
    
    // Process the IO request
    // globals.MutexProcesosUsandoIO.Lock()
	// defer globals.MutexProcesosUsandoIO.Unlock()
    if globals.ProcesosUsandoIO[ioDevice.Puerto] == 0 {
        pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
        globals.ProcesosUsandoIO[ioDevice.Puerto] = pid

		for i, io := range globals.IOsActivas {
			if io.Puerto == ioDevice.Puerto {
				globals.IOsActivas[i].Ocupado = true // Update the IO in the active list
				break
			}
		}
        
        utils.CambiarExecABlocked(pcb, cpuId)
        
        go utils.VerificarTiempoSuspension(pid)
        url := fmt.Sprintf("http://%s:%d/iniciar_io", ioDevice.Ip, ioDevice.Puerto)
        body := utils_globales.ConvertirAJson(globals_structs.TrabajoIO{
            PID:    pid,
            Tiempo: time,
        })
        r := utils_globales.EnviarPostRequest(url, body)
        defer r.Body.Close()
        
        slog.Info(fmt.Sprintf("## PID: %d - Bloqueado por IO: %s", pid, name))
        return
    } else {
        // IO device is occupied, add to wait list
        slog.Info(fmt.Sprintf("## PID: %d - Agregado a la lista de espera del IO: %s", pid, name))
        pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
        //globals.MutexProcesosEsperandoIO.Lock()
        globals.ProcesosEsperandoIO[name] = append(globals.ProcesosEsperandoIO[name], globals_structs.TrabajoIO{
            PID:    pid,
            Tiempo: time,
        })
        //globals.MutexProcesosEsperandoIO.Unlock()
        
        utils.CambiarExecABlocked(pcb, cpuId)
        
        slog.Info(fmt.Sprintf("## PID: %d - Bloqueado por IO: %s", pid, name))
        return
    }
	// for _, io := range globals.IOsActivas {
	// 	if io.Nombre == name {

	// 		globals.MutexProcesosUsandoIO.Lock()
	// 		if globals.ProcesosUsandoIO[name] == 0 {
	// 			pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
	// 			globals.ProcesosUsandoIO[name] = pid

	// 			utils.CambiarExecABlocked(pcb, cpuId)

	// 			go utils.VerificarTiempoSuspension(pid)
	// 			url := fmt.Sprintf("http://%s:%d/iniciar_io", io.Ip, io.Puerto)
	// 			body := utils_globales.ConvertirAJson(globals_structs.TrabajoIO{
	// 				PID:    pid,
	// 				Tiempo: time,
	// 			})
	// 			r := utils_globales.EnviarPostRequest(url, body)
	// 			defer r.Body.Close()
	// 			globals.MutexProcesosUsandoIO.Unlock()
				
	// 			return
	// 		} else {
	// 			// ESTE CASO ES CUANDO EXISTE UN IO Y ESTA OCUPADO
	// 			// USANDO, SE AGREGA A LA LISTA DE ESPERA
	// 			slog.Info(fmt.Sprintf("## PID: %d - Agregado a la lista de espera del IO: %s", pid, name))
	// 			pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
	// 			globals.MutexProcesosEsperandoIO.Lock()
	// 			globals.ProcesosEsperandoIO[name] = append(globals.ProcesosEsperandoIO[name], globals_structs.TrabajoIO{
	// 				PID:    pid,
	// 				Tiempo: time,
	// 			})
	// 			globals.MutexProcesosEsperandoIO.Unlock()

	// 			utils.CambiarExecABlocked(pcb, cpuId)
	// 		}
	// 		globals.MutexProcesosUsandoIO.Unlock()
	// 		slog.Info(fmt.Sprintf("## PID: %d - Bloqueado por IO: %s", pid, name))
	// 	} else {
	// 		// ESTE CASO ES CUANDO NO EXISTE UN IO CON ESE NOMBRE
	// 		slog.Error(fmt.Sprintf("## PID: %d - Error: No existe un IO con el nombre %s", pid, name))
	// 		EXIT(pid, cpuId, false)
	// 		return
	// 	}
	// }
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

func Dump_memory(pid int) {
	// Enviar un mensaje a memoria para que realice un dump de la memoria
	url := fmt.Sprintf("http://%s:%d/dump_memory?pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pid)
	response := utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()
	//utils_globales.EnviarMensaje(utils.GetIpMemoria(), utils.GetPuertoMemoria(), "Dump de memoria solicitado")
}

func Exit_proceso_Bloqueado(){
	pid := <-globals.CanalEXIT
	EXIT(pid, -1, true) // Llamar a EXIT para el proceso que estaba bloqueado
}