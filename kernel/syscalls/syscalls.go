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
	if !estaBloqueado {
		utils.RegistrarCambioEstado(pid, "EXEC", "EXIT")
		utils.LiberarCpu(cpuId)

		globals.MutexExec.Lock()
		for i, p := range globals.ColaExec {
			if p.PID == pid {
				globals.ColaExec = append(globals.ColaExec[:i], globals.ColaExec[i+1:]...)
				globals.MutexExec.Unlock()
				break
			}
		}
	}
	globals.MutexPCB.Lock()
	pcb := globals.Procesos[pid]
	globals.MutexPCB.Unlock()
	utils.FinalizarProceso(pcb)

	globals.CanalColaReady <- 1

	slog.Info(fmt.Sprintf("## PID: %d - Métricas de estado: NEW %d %d, READY %d %d, EXEC %d %d, BLOCKED %d %d, SUSP.READY %d %d, SUSP.BLOCKED %d %d", 
	pid, pcb.ME["NEW"], pcb.MT["NEW"], 
	pcb.ME["READY"], pcb.MT["READY"], 
	pcb.ME["EXEC"], pcb.MT["EXEC"], 
	pcb.ME["BLOCKED"], pcb.MT["BLOCKED"], 
	pcb.ME["SUSP.READY"], pcb.MT["SUSP.READY"], 
	pcb.ME["SUSP.BLOCKED"], pcb.MT["SUSP.BLOCKED"]))

	globals.MutexEsperandoMemoria.Lock()
	if globals.EsperandoMemoria {
		globals.CanalMemoriaLibre <- true
	}
	globals.MutexEsperandoMemoria.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d - Finaliza el proceso", pid))

}

// Syscalls de Entrada Salida

func IO(name string, time int, cpuId int, pid int) {
	globals.MutexIOs.Lock()
	defer globals.MutexIOs.Unlock()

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
        slog.Warn(fmt.Sprintf("## PID: %d - WARNING: No existe un IO con el nombre %s", pid, name))
        EXIT(pid, cpuId, false)
        return
    }
    
    if globals.ProcesosUsandoIO[ioDevice.Puerto] == 0 {
        pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
        globals.ProcesosUsandoIO[ioDevice.Puerto] = pid

		for i, io := range globals.IOsActivas {
			if io.Puerto == ioDevice.Puerto {
				globals.IOsActivas[i].Ocupado = true // Update the IO in the active list
				break
			}
		}
        
        stopchan := utils.CambiarExecABlocked(pcb, cpuId)
		globals.CanalColaReady <- 1
        go utils.VerificarTiempoSuspension(pid, stopchan)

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
        globals.ProcesosEsperandoIO[name] = append(globals.ProcesosEsperandoIO[name], globals_structs.TrabajoIO{
            PID:    pid,
            Tiempo: time,
        })
        
        stopchan := utils.CambiarExecABlocked(pcb, cpuId)
		go utils.VerificarTiempoSuspension(pid, stopchan)
		globals.CanalColaReady <- 1

        slog.Info(fmt.Sprintf("## PID: %d - Bloqueado por IO: %s", pid, name))
        return
    }
}

//TODO BLOQUEAR PROCESO EN DUMP
func Dump_memory(pid int, cpuId int) {
	// Enviar un mensaje a memoria para que realice un dump de la memoria
	pcb := utils.RegistrarCambioEstado(pid, "EXEC", "BLOCKED")
	stopchan := utils.CambiarExecABlocked(pcb, cpuId)
	globals.CanalColaReady <- 1
	go utils.VerificarTiempoSuspension(pid, stopchan)

	url := fmt.Sprintf("http://%s:%d/dump_memory?pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pid)
	response := utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()

	globals.MutexBlocked.Lock()
	for i, blocked := range globals.ColaBlocked {
		if blocked.PID == pid {
			globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
			break
		}
	}
	globals.MutexBlocked.Unlock()

	globals.MutexReady.Lock()
	stopchan <- true
	pcb = utils.RegistrarCambioEstado(pid, "BLOCKED", "READY")
	globals.ColaReady = append(globals.ColaReady, pcb)
	globals.MutexReady.Unlock()

	//utils_globales.EnviarMensaje(utils.GetIpMemoria(), utils.GetPuertoMemoria(), "Dump de memoria solicitado")
}

func Exit_proceso_Bloqueado(){
	pid := <-globals.CanalEXIT
	EXIT(pid, -1, true) // Llamar a EXIT para el proceso que estaba bloqueado
}