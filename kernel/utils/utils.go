package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"time"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func CrearPCB(path string, tamanio  int) {
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID: globals.PID,
		PC: 0,
		ME: map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "SUSP.BLOCKED": 0, "SUSP.READY":0},  
		MT: map[string]int64{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "SUSP.BLOCKED": 0, "SUSP.READY":0},
		CODE: path,
		TAMANIO: tamanio,
		CPUid: -1, // Inicialmente no asignado a ninguna CPU  
	}
	// Inicializar el registro de timestamp para este proceso
	globals.MutexTimestamps.Lock()
    globals.EstadoActualTimestamps[pcb.PID] = make(map[string]int64)
    globals.EstadoActualTimestamps[pcb.PID]["NEW"] = time.Now().UnixMilli()
	globals.MutexTimestamps.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d Se crea el proceso - Estado: NEW", pcb.PID))

	globals.MutexPCB.Lock()
	globals.Procesos[pcb.PID] = pcb
	globals.MutexPCB.Unlock()

	globals.MutexNew.Lock()
	globals.ColaNew = append(globals.ColaNew, pcb)
	globals.MutexNew.Unlock()

	if globals.KernelConfig.Scheduler_algorithm != "FIFO" {
		globals.MutexSJFQueue.Lock()
		globals.SJFQueue[pcb.PID] = globals.SJFStruct{
			PID: pcb.PID,
			EstimacionAnterior: int64(globals.KernelConfig.Initial_estimate),
			RafagaCPU: 0,
			EstimadoSiguiente: int64(globals.KernelConfig.Initial_estimate),
		}
		globals.MutexSJFQueue.Unlock()
	}

	globals.CanalColaNew <- 1 // Notifica que hay un nuevo proceso en la cola de NEW
}


func HayEspacioEnMemoria(pcb globals.PCB, estaSuspendido bool) bool{
	if estaSuspendido {
		url := fmt.Sprintf("http://%s:%d/hay_espacio?tamanio_proceso=%d&pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.TAMANIO, pcb.PID)
	
		response:= utils_globales.EnviarGetRequest(url)
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK { 
			return false 
		} else  {
			return true
		} 
	}
	url := fmt.Sprintf("http://%s:%d/inicializar_proceso?tamanio_proceso=%d&pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.TAMANIO, pcb.PID)
	
	response:= utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { 
		return false 
	} else  {
		return true
	} 
}

func CpuExiste(id int) bool {
    for _, cpu := range globals.CPUsActivas {
        if cpu.Id == id {
            return true
        }
    }
    return false
}


func CargarCodigo(pcb globals.PCB) {
	payload := globals.PseudocodigoRequest{
        PID:           pcb.PID,
        NombreProceso: pcb.CODE,
    }

    jsonData, err := json.Marshal(payload)
    if err != nil {
		fmt.Println("error serializando JSON: %w", err)
        return 
    }
	url := fmt.Sprintf("http://%s:%v/cargar_pseudocodigo", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
		fmt.Println("error haciendo POST a memoria: %w", err)
        return 
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
		fmt.Printf("memoria devolvió código inesperado: %d", resp.StatusCode)
        return 
    }

    slog.Debug("Pseudocódigo enviado correctamente a Memoria")
}

func CicloInstruccionCpu(pcb globals.PCB, datosCpu globals_structs.DatosCPU, stopChan chan bool) {
	globals.MutexesCPU[datosCpu.Id].Lock()
	for {
		select {
			case <-stopChan:
				slog.Debug(fmt.Sprintf("CPU: %d detuvo su ejecución", datosCpu.Id))
				globals.CanalColaReady <- 1
				globals.MutexesCPU[datosCpu.Id].Unlock()
				return
			default:	
		}
		env := globals_structs.CicloInstruccionRequest{
			PID: pcb.PID,
			PC:  pcb.PC,
		}

		jsonData, err:= json.Marshal(env)
		if err != nil {
			fmt.Println("error serializando JSON: %w", err)
			return
		}

		
        select {
        case <-stopChan:
            slog.Debug(fmt.Sprintf("CPU: %d detuvo su ejecución", datosCpu.Id))
            return
        default:
            // Continue with execution
        }
		
		url := fmt.Sprintf("http://%s:%v/ciclo_instruccion", datosCpu.Ip, datosCpu.Puerto)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Println("error haciendo POST a cpu: %w", err)
			return 
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			slog.Error(fmt.Sprintf("cpu id: %d devolvió código inesperado: %d",datosCpu.Id ,resp.StatusCode))
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				// Handle read error
				return
			}
			errorMsg := string(bodyBytes)
			slog.Error(fmt.Sprintf("Error: %d - %s\n", resp.StatusCode, errorMsg))
			os.Exit(1) 
		}
		
		var respData map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
			fmt.Printf("error decodificando respuesta: %v\n", err)
			return
		}
		
		// Update PC with the new value
		if nuevoPC, ok := respData["nuevo_pc"].(float64); ok {
			globals.MutexPCB.Lock()
			pcb = globals.Procesos[pcb.PID]
			pcb.PC = int(nuevoPC)
			// Actualizar el PCB
			globals.Procesos[pcb.PID] = pcb
			globals.MutexPCB.Unlock()
			slog.Debug(fmt.Sprintf("Ciclo de instrucción ejecutado correctamente, nuevo PC: %d\n", pcb.PC))
		} else {
			slog.Error("Error: No se pudo obtener el nuevo PC de la respuesta")
			os.Exit(0)
		}
	}
}

func DesactivarIO(datosIo globals_structs.DatosIO) {
	// Eliminar el IO de la lista de IOs activas
	for i, io := range globals.IOsActivas {
		if io.Puerto == datosIo.Puerto {
			globals.IOsActivas = append(globals.IOsActivas[:i], globals.IOsActivas[i+1:]...)
			break
		}
	}

	for len(globals.ProcesosEsperandoIO[datosIo.Nombre]) > 0 {
		trabajo := globals.ProcesosEsperandoIO[datosIo.Nombre][0]
		globals.ProcesosEsperandoIO[datosIo.Nombre] = globals.ProcesosEsperandoIO[datosIo.Nombre][1:]
		CambiarProcesoBlockedAExit(trabajo.PID)
		globals.CanalEXIT <- trabajo.PID
		slog.Debug(fmt.Sprintf("Proceso %d cambiado a EXIT por desactivación de IO %s", trabajo.PID, datosIo.Nombre))
		
	}

	slog.Info(fmt.Sprintf("IO desactivada correctamente: %s", datosIo.Nombre))
}

func BuscarIo(nombre string) (globals_structs.DatosIO, bool) {
	for _, io := range globals.IOsActivas {
		if io.Nombre == nombre && !io.Ocupado {
			return io, true
		}
	}
	return globals_structs.DatosIO{}, false
}

func CambiarProcesoBlockedAExit(pid int) {
	// Cambiar el estado del proceso a EXIT

	estaBlocked := EstaBlocked(pid)
	if estaBlocked{
		RegistrarCambioEstado(pid, "BLOCKED", "EXIT")
		// Eliminar el proceso de la cola de BLOCKED
		globals.MutexBlocked.Lock()
		for i, p := range globals.ColaBlocked {
			if p.PID == pid {
				globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
				globals.MutexBlocked.Unlock()
				break
			}
		}
	} else {
		RegistrarCambioEstado(pid, "SUSP.BLOCKED", "EXIT")
		globals.MutexSuspBlocked.Lock()
		for i, p := range globals.ColaSuspBlocked {
			if p.PID == pid {
				globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
				globals.MutexSuspBlocked.Unlock()
				break
			}
		}
	}
	slog.Debug(fmt.Sprintf("Proceso %d cambiado a EXIT", pid))
}

func FifoLargoPlazo(){
	for {
        <-globals.CanalColaNew																				// Este canal activa el planificador
        slog.Debug("Planificador de Largo Plazo: Procesando cola de NEW")
        
        globals.MutexNew.Lock()
		newNotEmpty := len(globals.ColaNew) > 0																// Se verifica si hay procesos en la cola de NEW
		globals.MutexNew.Unlock()
		
		globals.MutexSuspReady.Lock()
		suspReadyNotEmpty := len(globals.ColaSuspReady) > 0													// Se verifica si hay procesos en la cola de SUSP.READY
		globals.MutexSuspReady.Unlock()
		if suspReadyNotEmpty {
			globals.MutexSuspReady.Lock()
			pcb := globals.ColaSuspReady[0]	
			globals.MutexSuspReady.Unlock()													
			if HayEspacioEnMemoria(pcb, true) {															    // Se verifica si hay espacio en memoria para el proceso
				CambiarSuspReadyAReady(pcb)																	// Solo se cambia a Ready si hay espacio en memoria
				globals.CanalColaReady <- 1																// Notificar que hay un nuevo proceso en la cola de READY
			} else {
				slog.Info(fmt.Sprintf("## PID: %d - No hay suficiente espacio en memoria, esperando que finalice un proceso", pcb.PID))
				go func() {
					globals.MutexEsperandoMemoria.Lock()
					globals.EsperandoMemoria = true
					globals.MutexEsperandoMemoria.Unlock()

					<-globals.CanalMemoriaLibre														// Esperar a que se haya liberado memoria

					globals.MutexEsperandoMemoria.Lock()
					globals.EsperandoMemoria = false
					globals.MutexEsperandoMemoria.Unlock()
					
					globals.CanalColaNew <- 1															// Reintentar procesar la cola de NEW
				}()
			}
			continue
		}																
		
		if !suspReadyNotEmpty {
			if newNotEmpty {
				globals.MutexNew.Lock()
				pcb := globals.ColaNew[0]																	// Se obtiene el primer proceso de la cola de NEW
				globals.MutexNew.Unlock()

				if HayEspacioEnMemoria(pcb, false) {															    // Se verifica si hay espacio en memoria para el proceso
					cambiarNewAReady(pcb)																	// Solo se cambia a Ready si hay espacio en memoria
					globals.CanalColaReady <- 1																// Notificar que hay un nuevo proceso en la cola de READY
				} else {
					slog.Info(fmt.Sprintf("## PID: %d - No hay suficiente espacio en memoria, esperando que finalice un proceso", pcb.PID))
					go func() {
						globals.MutexEsperandoMemoria.Lock()
						globals.EsperandoMemoria = true
						globals.MutexEsperandoMemoria.Unlock()
	
						<-globals.CanalMemoriaLibre														// Esperar a que se haya liberado memoria
	
						globals.MutexEsperandoMemoria.Lock()
						globals.EsperandoMemoria = false
						globals.MutexEsperandoMemoria.Unlock()
						
						globals.CanalColaNew <- 1															// Reintentar procesar la cola de NEW
					}()
				}
			}
		}
    }
}

func PmcpLargoPlazo(){
	for {
		// Espera a que haya procesos en la cola de NEW
		<-globals.CanalColaNew
		slog.Info("Planificador de Largo Plazo: Procesando cola de NEW")

		globals.MutexNew.Lock()
		sort.Slice(globals.ColaNew, func(i, j int) bool {
			return globals.ColaNew[i].TAMANIO < globals.ColaNew[j].TAMANIO
		})
		newNotEmpty := len(globals.ColaNew) > 0																// Se verifica si hay procesos en la cola de NEW
		globals.MutexNew.Unlock()
		
		globals.MutexSuspReady.Lock()
		suspReadyNotEmpty := len(globals.ColaSuspReady) > 0													// Se verifica si hay procesos en la cola de SUSP.READY
		globals.MutexSuspReady.Unlock()
		if suspReadyNotEmpty {
			globals.MutexSuspReady.Lock()
			pcb := globals.ColaSuspReady[0]	
			globals.MutexSuspReady.Unlock()													
			if HayEspacioEnMemoria(pcb, true) {															    // Se verifica si hay espacio en memoria para el proceso
				CambiarSuspReadyAReady(pcb)																	// Solo se cambia a Ready si hay espacio en memoria
				globals.CanalColaReady <- 1																// Notificar que hay un nuevo proceso en la cola de READY
			} else {
				slog.Info(fmt.Sprintf("## PID: %d - No hay suficiente espacio en memoria, esperando que finalice un proceso", pcb.PID))
				go func() {
					globals.MutexEsperandoMemoria.Lock()
					globals.EsperandoMemoria = true
					globals.MutexEsperandoMemoria.Unlock()

					<-globals.CanalMemoriaLibre														// Esperar a que se haya liberado memoria

					globals.MutexEsperandoMemoria.Lock()
					globals.EsperandoMemoria = false
					globals.MutexEsperandoMemoria.Unlock()
					
					globals.CanalColaNew <- 1															// Reintentar procesar la cola de NEW
				}()
			}
			continue
		}																
		
		if !suspReadyNotEmpty {
			if newNotEmpty {
				globals.MutexNew.Lock()
				pcb := globals.ColaNew[0]																	// Se obtiene el primer proceso de la cola de NEW
				globals.MutexNew.Unlock()

				if HayEspacioEnMemoria(pcb, false) {															    // Se verifica si hay espacio en memoria para el proceso
					cambiarNewAReady(pcb)																	// Solo se cambia a Ready si hay espacio en memoria
					globals.CanalColaReady <- 1																// Notificar que hay un nuevo proceso en la cola de READY
				} else {
					slog.Info(fmt.Sprintf("## PID: %d - No hay suficiente espacio en memoria, esperando que finalice un proceso", pcb.PID))
					go func() {
						globals.MutexEsperandoMemoria.Lock()
						globals.EsperandoMemoria = true
						globals.MutexEsperandoMemoria.Unlock()

						<-globals.CanalMemoriaLibre														// Esperar a que se haya liberado memoria

						globals.MutexEsperandoMemoria.Lock()
						globals.EsperandoMemoria = false
						globals.MutexEsperandoMemoria.Unlock()
						
						globals.CanalColaNew <- 1															// Reintentar procesar la cola de NEW
					}()
				}
			}
		}
		slog.Info("Planificador de Largo Plazo: Finalizado procesamiento de cola de NEW")
	}
}

func cambiarNewAReady(pcb globals.PCB) {
	// Agregar el proceso a la cola de READY
	globals.MutexReady.Lock()
	pcb = RegistrarCambioEstado(pcb.PID, "NEW", "READY")
	globals.ColaReady = append(globals.ColaReady, pcb)
	globals.MutexReady.Unlock()
	
	// Eliminar el proceso de la cola de NEW
	globals.MutexNew.Lock()
	globals.ColaNew = globals.ColaNew[1:]
	globals.MutexNew.Unlock()

	// Cargar el código del proceso en memoria
	CargarCodigo(pcb)
}

func FifoCortoPlazo() {
	for {
		<-globals.CanalColaReady
		// <-globals.CanalCpuFinalizada 
		globals.MutexReady.Lock()
		if len(globals.ColaReady) > 0 && CpuDesocupadas() {
			pcb := globals.ColaReady[0]
			globals.ColaReady = globals.ColaReady[1:]
			globals.MutexCpusActivas.Lock()
			ejecutarProceso(pcb)
			globals.MutexCpusActivas.Unlock()
			slog.Debug(fmt.Sprintf("Planificador de Corto Plazo: Proceso %d movido de READY a EXEC", pcb.PID))
		}
		globals.MutexReady.Unlock()
	}
}

func SjfCortoPlazo() {
	for {
		<-globals.CanalColaReady
		globals.MutexReady.Lock()
		if len(globals.ColaReady) > 0 && CpuDesocupadas() {
			// Ordenar la cola de READY por estimación SJF
			
			// for i := 0; i < len(globals.ColaReady); i++ {
			// 	// Calcular la rafaga SJF para cada proceso en la cola
			// 	CalcularRafagaSJF(globals.ColaReady[i].PID)
			// }
			pcb := BuscarRafagaMasCorta()
			for i, p := range globals.ColaReady {
				if p.PID == pcb.PID {
					globals.ColaReady = append(globals.ColaReady[:i], globals.ColaReady[i+1:]...)
					break
				}
			}
			globals.MutexCpusActivas.Lock()
			ejecutarProceso(pcb)
			globals.MutexCpusActivas.Unlock()
			slog.Debug(fmt.Sprintf("Planificador de Corto Plazo: Proceso %d movido de READY a EXEC", pcb.PID))
		}
		globals.MutexReady.Unlock()
	}

}

func SrtCortoPlazo() {
	for {
		<-globals.CanalColaReady
		
		globals.MutexReady.Lock()

		globals.MutexExec.Lock()
		if len(globals.ColaExec) > 0 {
			for _,pcb := range globals.ColaExec {
				ActualizarRafagaCPU(pcb.PID)
			}
		}
		globals.MutexExec.Unlock()

		if len(globals.ColaReady) > 0 {
			// Ordenar la cola de READY por estimación SJF
			pcb := BuscarRafagaMasCorta()
			
			// Verificar si las CPUs están ocupadas
			if !CpuDesocupadas() {
				pcbEXEC, tiempoRestante := BuscaRafagaMasLarga()

				globals.MutexSJFQueue.Lock()
                estimadoSiguiente := globals.SJFQueue[pcb.PID].EstimadoSiguiente
                globals.MutexSJFQueue.Unlock()

				if tiempoRestante > estimadoSiguiente {
					// Desalojar el proceso de EXEC y moverlo a READY si la rafaga restante del proceso en EXEC es mayor a la rafaga a ejecutar del proceso en READY
					DesalojarProceso(pcbEXEC, pcb)
				} else {
					slog.Debug(fmt.Sprintf("## PID: %d - No se desalojó, la rafaga es menor a la estimada", pcbEXEC.PID))
				}
			} else {

				for i, p := range globals.ColaReady {
					if p.PID == pcb.PID {
						globals.ColaReady = append(globals.ColaReady[:i], globals.ColaReady[i+1:]...)
						break
					}
				}
				globals.MutexCpusActivas.Lock()
				ejecutarProceso(pcb)
				globals.MutexCpusActivas.Unlock()
				slog.Debug(fmt.Sprintf("Planificador de Corto Plazo: Proceso %d movido de READY a EXEC", pcb.PID))
			}
		}

		globals.MutexReady.Unlock()
	}
}

func CpuDesocupadas() bool {
	globals.MutexCpusActivas.Lock()
	defer globals.MutexCpusActivas.Unlock()
	if len(globals.CPUsActivas) == 0 {
		slog.Debug("No hay CPUs activas disponibles")
		return false
	}
	for _, cpu := range globals.CPUsActivas {
		if !cpu.Ocupado {
			return true
		}
	}
	return false
}

func ejecutarProceso(pcb globals.PCB) {
	// Aquí se implementaría la lógica para ejecutar el proceso en la CPU
	// Por ejemplo, se podría enviar una solicitud a la CPU para que comience a ejecutar el proceso
	pcb = RegistrarCambioEstado(pcb.PID, "READY", "EXEC")
	
	cpu := obtenerCpuLibre()
	pcb.CPUid = cpu.Id // Asignar la CPU al PCB

	globals.MutexPCB.Lock()
	globals.Procesos[pcb.PID] = pcb // Actualizar el PCB en el mapa global
	globals.MutexPCB.Unlock()

	globals.MutexExec.Lock()
	globals.ColaExec = append(globals.ColaExec, pcb)
	globals.MutexExec.Unlock()

	globals.MutexCPUsControl.Lock()
    control := &globals.CPUControl{StopChan: make(chan bool, 1)}
    globals.CanalesCPUsControl[cpu.Id] = control
    globals.MutexCPUsControl.Unlock()
	
	globals.MutexRafagaCPU.Lock()
	globals.RafagaCPU[pcb.PID] = time.Now().UnixMilli()
	globals.MutexRafagaCPU.Unlock()

	go CicloInstruccionCpu(pcb, cpu, control.StopChan)
}

func obtenerCpuLibre() globals_structs.DatosCPU {
	for i, cpu := range globals.CPUsActivas {
		if !cpu.Ocupado {
			cpu.Ocupado = true // Marcar la CPU como ocupada
			globals.CPUsActivas[i] = cpu // Actualizar la CPU en el array
			return cpu
		}
	}
	slog.Debug("No hay CPUs libres disponibles")
	return globals_structs.DatosCPU{} // Retorna una CPU vacía si no hay CPUs libres
}

// RegistrarCambioEstado actualiza las métricas de tiempo cuando un proceso cambia de estado
func RegistrarCambioEstado(pid int, estadoAnterior, nuevoEstado string) globals.PCB {				// NO MODIFICA LAS COLAS, SOLO ACTUALIZA LAS METRICAS DEL PCB
	globals.MutexPCB.Lock()
	defer globals.MutexPCB.Unlock()
    pcb := globals.Procesos[pid]
    ahora := time.Now().UnixMilli()
	
    
    // Si existe un timestamp para el estado anterior, calculamos el tiempo transcurrido
	globals.MutexTimestamps.Lock()
    if timestamp, ok := globals.EstadoActualTimestamps[pid][estadoAnterior]; ok {
        tiempoTranscurrido := ahora - timestamp
        // Sumamos el tiempo transcurrido a la métrica acumulada
        pcb.MT[estadoAnterior] += tiempoTranscurrido
        // Actualizamos el PCB en el mapa global
        globals.Procesos[pid] = pcb
    }
	globals.MutexTimestamps.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d Pasa del estado %s al estado %s", pid, estadoAnterior, nuevoEstado))
	if nuevoEstado == "EXIT" {
		return pcb
	}
    
    // Registrar el timestamp de entrada al nuevo estado
	globals.MutexTimestamps.Lock()
    globals.EstadoActualTimestamps[pid][nuevoEstado] = ahora
	globals.MutexTimestamps.Unlock()
    
    // Incrementar contador del nuevo estado
    pcb.ME[nuevoEstado]++
    globals.Procesos[pid] = pcb
    
    slog.Debug(fmt.Sprintf("Proceso %d cambió de %s a %s. Tiempo en %s: %d ms", 
        pid, estadoAnterior, nuevoEstado, estadoAnterior, pcb.MT[estadoAnterior]))

	return pcb
}

func LiberarCpu(cpuId int) {
	globals.MutexCPUsControl.Lock()
	defer globals.MutexCPUsControl.Unlock()
	if control, ok := globals.CanalesCPUsControl[cpuId]; ok {
		control.StopChan <- true
		slog.Info(fmt.Sprintf("Liberando CPU: %d", cpuId))
		delete(globals.CanalesCPUsControl, cpuId) // Eliminar el canal de control de la CPU

		globals.MutexCpusActivas.Lock()
        for i, cpu := range globals.CPUsActivas {
            if cpu.Id == cpuId {
                
                url := fmt.Sprintf("http://%s:%d/desalojar", cpu.Ip, cpu.Puerto)
                response := utils_globales.EnviarGetRequest(url)
				defer response.Body.Close()

				cpu.Ocupado = false // Marcar la CPU como libre
                globals.CPUsActivas[i] = cpu // Actualizar la CPU en el array

                slog.Debug(fmt.Sprintf("CPU %d liberada", cpuId))
				globals.MutexCpusActivas.Unlock()

                return
            }
        }
        slog.Error(fmt.Sprintf("No se encontró la CPU con ID %d en CPUsActivas", cpuId))
		os.Exit(1) 
	} else {
		slog.Error(fmt.Sprintf("No se encontró el control de la CPU %d", cpuId))
		os.Exit(1)
	}
}

func FinalizarProceso(pcb globals.PCB) {
	// Eliminar el proceso de la lista de procesos
	url := fmt.Sprintf("http://%s:%d/finalizar_proceso?pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.PID)
	response := utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al finalizar el proceso %d: %s", pcb.PID, response.Status))
		os.Exit(1)
	}
	globals.MutexPCB.Lock()
	delete(globals.Procesos, pcb.PID)
	globals.MutexPCB.Unlock()
	slog.Debug(fmt.Sprintf("Proceso %d finalizado y eliminado de la lista de procesos", pcb.PID))
}

func CambiarExecABlocked(pcb globals.PCB, cpuId int) chan bool{
	// Cambiar el estado del proceso a BLOCKED
	globals.MutexExec.Lock()
	for i, execPcb := range globals.ColaExec {
		if execPcb.PID == pcb.PID {
			globals.ColaExec = append(globals.ColaExec[:i], globals.ColaExec[i+1:]...)
			break
		}
	}
	globals.MutexExec.Unlock()

	globals.MutexBlocked.Lock()
	globals.ColaBlocked = append(globals.ColaBlocked, pcb)
	globals.MutexBlocked.Unlock()

	globals.MutexBlockedControl.Lock()
    control := &globals.BlockedControl{StopChan: make(chan bool, 1)}
    globals.CanalesBlockedControl[pcb.PID] = control
    globals.MutexBlockedControl.Unlock()

	LiberarCpu(cpuId)
	if globals.KernelConfig.Scheduler_algorithm != "FIFO" {
		ActualizarRafagaCPU(pcb.PID)
		CalcularRafagaSJF(pcb.PID)
	}
	slog.Debug(fmt.Sprintf("Proceso %d cambiado a BLOCKED", pcb.PID))

	return control.StopChan
}

func VerificarTiempoSuspension(pid int, stopchan chan bool) {
	// Espera el tiempo especificado y luego cambia el estado del proceso
	time.Sleep(time.Duration(globals.KernelConfig.Suspension_time) * time.Millisecond)

	select {
	case <-stopchan:
		slog.Debug(fmt.Sprintf("Proceso %d paso a READY antes de completar el tiempo de suspensión", pid))
		return 
	default:
		globals.MutexBlocked.Lock()
		for i, proceso := range globals.ColaBlocked {
			if proceso.PID == pid {
				
				globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
				
				SuspenderProceso(proceso)

				globals.MutexBlocked.Unlock()
				globals.CanalMemoriaLibre <- true // Notificar que se ha liberado memoria
				return
			}
		}
		globals.MutexBlocked.Unlock()
		slog.Debug(fmt.Sprintf("Proceso %d no encontrado en la cola de BLOCKED para cambiar a SUSP.BLOCKED", pid))
	}
}

func SuspenderProceso(pcb globals.PCB) {

	pcb = RegistrarCambioEstado(pcb.PID, "BLOCKED", "SUSP.BLOCKED")

	globals.MutexSuspBlocked.Lock()
	globals.ColaSuspBlocked = append(globals.ColaSuspBlocked, pcb)
	url := fmt.Sprintf("http://%s:%d/mandar_a_swap?pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.PID)
	r := utils_globales.EnviarGetRequest(url)
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al mandar a swap el proceso %d: %s", pcb.PID, r.Status))
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			// Handle read error
			return
		}
		errorMsg := string(bodyBytes)
		slog.Error(fmt.Sprintf("Error: %d - %s\n", r.StatusCode, errorMsg))
		os.Exit(1)
	}
	slog.Debug(fmt.Sprintf("Proceso %d suspendido y enviado a swap", pcb.PID))
	globals.MutexSuspBlocked.Unlock()

	slog.Debug(fmt.Sprintf("Proceso %d suspendido y movido a SUSP.BLOCKED", pcb.PID))
}

func CambiarSuspReadyAReady(pcb globals.PCB) {
	// Mover procesos de SUSP.READY a READY
	pcb = RegistrarCambioEstado(pcb.PID, "SUSP.READY", "READY")

	url := fmt.Sprintf("http://%s:%d/recuperar_de_swap?pid=%d&tamaño=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.PID, pcb.TAMANIO)
	r := utils_globales.EnviarGetRequest(url)
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al recuperar el proceso %d de swap: %s", pcb.PID, r.Status))
		os.Exit(1)
	}
	globals.MutexSuspReady.Lock()
	for i, p := range globals.ColaSuspReady {
		if p.PID == pcb.PID {
			globals.ColaSuspReady = append(globals.ColaSuspReady[:i], globals.ColaSuspReady[i+1:]...)
			break
		}
	}
	globals.MutexSuspReady.Unlock()

	globals.MutexReady.Lock()
	globals.ColaReady = append(globals.ColaReady, pcb)
	globals.MutexReady.Unlock()

	slog.Debug(fmt.Sprintf("Proceso %d movido de SUSP.READY a READY", pcb.PID))


}

func CalcularRafagaSJF(pid int){
	// Calcular la rafaga SJF para el proceso dado
	alfa := globals.KernelConfig.Alpha
	sjfProceso := globals.SJFQueue[pid]
	estimacionSiguiente := alfa * float32(sjfProceso.RafagaCPU) + (1 - alfa) * float32(sjfProceso.EstimacionAnterior)

	globals.MutexSJFQueue.Lock()
	globals.SJFQueue[pid] = globals.SJFStruct{
		PID: sjfProceso.PID,
		EstimacionAnterior: sjfProceso.EstimadoSiguiente,
		RafagaCPU: sjfProceso.RafagaCPU,
		EstimadoSiguiente: int64(estimacionSiguiente),
	}
	slog.Info(fmt.Sprintf("## PID: %d - Estimacion Siguiente: %v, Rafaga de CPU anterior: %v, Estimacion Anterior: %v", pid, globals.SJFQueue[pid].EstimadoSiguiente, globals.SJFQueue[pid].RafagaCPU, globals.SJFQueue[pid].EstimacionAnterior))
	globals.MutexSJFQueue.Unlock()
}

func CalcularRafagaSRT(){

}

func BuscarRafagaMasCorta() globals.PCB {
	// Buscar el proceso con la rafaga mas corta en la cola de READY
	globals.MutexSJFQueue.Lock()
	defer globals.MutexSJFQueue.Unlock()

	minRafaga := globals.SJFQueue[globals.ColaReady[0].PID].EstimadoSiguiente
	minIndex := 0

	for i, pcb := range globals.ColaReady {
		if globals.SJFQueue[pcb.PID].EstimadoSiguiente < minRafaga {
			minRafaga = globals.SJFQueue[pcb.PID].EstimadoSiguiente
			minIndex = i
		}
	}

	return globals.ColaReady[minIndex]
}

func ActualizarRafagaCPU(pid int) {
	// Actualizar la rafaga CPU del proceso en la cola SJF
	globals.MutexSJFQueue.Lock()
	defer globals.MutexSJFQueue.Unlock()

    ahora := time.Now().UnixMilli()
    
    // Protect the read from globals.RafagaCPU
    globals.MutexRafagaCPU.Lock()
    timestamp, ok := globals.RafagaCPU[pid]
    globals.MutexRafagaCPU.Unlock()
    
    if ok {
        tiempoTranscurrido := ahora - timestamp
        globals.SJFQueue[pid] = globals.SJFStruct{
            PID: globals.SJFQueue[pid].PID,
            EstimacionAnterior: globals.SJFQueue[pid].EstimacionAnterior,
            RafagaCPU: tiempoTranscurrido,
            EstimadoSiguiente: globals.SJFQueue[pid].EstimadoSiguiente,    
        }
    }
}

func BuscaRafagaMasLarga() (globals.PCB, int64){
	// Buscar el proceso con la rafaga mas larga en la cola de EXEC
	//maxRafaga := globals.RafagaCPU[globals.ColaExec[0].PID]
	globals.MutexExec.Lock()
	defer globals.MutexExec.Unlock()
	if len(globals.ColaExec) == 0 {
		slog.Warn("No hay procesos en EXEC para buscar la rafaga mas larga")
		return globals.PCB{}, 0
	}

	globals.MutexSJFQueue.Lock()
	tiempoRestante := globals.SJFQueue[globals.ColaExec[0].PID].EstimadoSiguiente - globals.SJFQueue[globals.ColaExec[0].PID].RafagaCPU
	maxIndex := 0

	for i, pcb := range globals.ColaExec {
		tiempoRestanteNuevo := globals.SJFQueue[pcb.PID].EstimadoSiguiente - globals.SJFQueue[pcb.PID].RafagaCPU
		if tiempoRestanteNuevo > tiempoRestante {
			tiempoRestante = tiempoRestanteNuevo
			maxIndex = i
		}
	}
	globals.MutexSJFQueue.Unlock()

	pcb := globals.ColaExec[maxIndex]
	slog.Debug(fmt.Sprintf("Proceso %d en EXEC con la mayor rafaga", pcb.PID))

	tiempoRestante = max(tiempoRestante, 0) // Asegurarse de que el tiempo restante no sea negativo
	slog.Info(fmt.Sprintf("## PID: %d - Rafaga por ejecutar: %d ms", pcb.PID, tiempoRestante))
	
	return pcb, tiempoRestante
}

func EstaBlocked(pid int) bool {
	globals.MutexBlocked.Lock()
	defer globals.MutexBlocked.Unlock()
	for _, p := range globals.ColaBlocked {
		if p.PID == pid {
			return true
		}
	}
	return false
}

// markIOAsUnoccupied marks the IO device as unoccupied
func MarkIOAsUnoccupied(puertoIO int) {
    for i, io := range globals.IOsActivas {
        if io.Puerto == puertoIO {
            globals.IOsActivas[i].Ocupado = false
            break
        }
    }
}

// processNextJobInQueue processes the next job in the IO queue if any
func ProcessNextJobInQueue(nombreIO string, puertoIO int) {
    if len(globals.ProcesosEsperandoIO[nombreIO]) == 0 {
		slog.Info(fmt.Sprintf("No hay procesos esperando IO en %s", nombreIO))
        return
    }

    // Get the next process waiting for this IO
    procesoSiguiente := globals.ProcesosEsperandoIO[nombreIO][0]
    globals.ProcesosUsandoIO[puertoIO] = procesoSiguiente.PID

    // Start IO operation for next process
    io, encontrada := BuscarIo(nombreIO)
    if encontrada {
        url := fmt.Sprintf("http://%s:%d/iniciar_io", io.Ip, io.Puerto)
        body, err := json.Marshal(globals_structs.TrabajoIO{
            PID:    procesoSiguiente.PID,
            Tiempo: procesoSiguiente.Tiempo,
        })
        if err != nil {
            slog.Error(fmt.Sprintf("Error al codificar el trabajo de IO: %v", err))
            return
        }

		slog.Info(fmt.Sprintf("## Sacando de la cola, Iniciando IO en %s para el proceso %d", nombreIO, procesoSiguiente.PID))
        
        r:= utils_globales.EnviarPostRequest(url, body)
        defer r.Body.Close()

		// Mark IO as occupied
		for i := range globals.IOsActivas {
			if globals.IOsActivas[i].Puerto == puertoIO {
				globals.IOsActivas[i].Ocupado = true
				break
			}
		}

        // Remove the process from the waiting queue
        globals.ProcesosEsperandoIO[nombreIO] = globals.ProcesosEsperandoIO[nombreIO][1:]
    } else {
        CambiarProcesoBlockedAExit(procesoSiguiente.PID)
    }
}


func MoveProcessToReady(pid int) {
    // First check if process is in BLOCKED queue
    globals.MutexBlocked.Lock()
    for i, proceso := range globals.ColaBlocked {
        if proceso.PID == pid {
			slog.Info(fmt.Sprintf("## PID: %d finalizó IO y pasa a READY", pid))
            // Remove from blocked queue
            globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
            globals.MutexBlocked.Unlock()
            
            // Register state change
            pcb := RegistrarCambioEstado(pid, "BLOCKED", "READY")
            
            // Add to ready queue
            globals.MutexReady.Lock()
            globals.ColaReady = append(globals.ColaReady, pcb)
            globals.MutexReady.Unlock()
            
            // Signal that there's a new process in READY
            globals.CanalColaReady <- 1
            
            slog.Debug(fmt.Sprintf("## PID: %d moved from BLOCKED to READY", pid))
            return
        }
    }
    globals.MutexBlocked.Unlock()
    
    // If not found in BLOCKED, check SUSP.BLOCKED
    globals.MutexSuspBlocked.Lock()
    for i, proceso := range globals.ColaSuspBlocked {
        if proceso.PID == pid {
            // Remove from suspended blocked queue
            globals.ColaSuspBlocked = append(globals.ColaSuspBlocked[:i], globals.ColaSuspBlocked[i+1:]...)
            globals.MutexSuspBlocked.Unlock()
            
            // Register state change
            pcb := RegistrarCambioEstado(pid, "SUSP.BLOCKED", "SUSP.READY")
            
            // Add to suspended ready queue
            globals.MutexSuspReady.Lock()
            globals.ColaSuspReady = append(globals.ColaSuspReady, pcb)
            globals.MutexSuspReady.Unlock()

			// Signal that there's a new process in SUSP.READY
			globals.CanalColaNew <- 1
            
            slog.Info(fmt.Sprintf("## PID: %d moved from SUSP.BLOCKED to SUSP.READY", pid))
            return
        }
    }
    globals.MutexSuspBlocked.Unlock()
    
    // Process not found in either queue
	slog.Warn(fmt.Sprintf("## PID: %d no estaba BLOCKED ni SUSP.BLOCKED", pid))
}

func DesalojarProceso(pcbEXEC globals.PCB, reemplazo globals.PCB) {

	// Desalojar el proceso en ejecución (pcbEXEC) 
	RegistrarCambioEstado(pcbEXEC.PID, "EXEC", "READY")
	globals.MutexExec.Lock()

	LiberarCpu(pcbEXEC.CPUid)

	for i, p := range globals.ColaExec {
		if p.PID == pcbEXEC.PID {
			globals.ColaExec = append(globals.ColaExec[:i], globals.ColaExec[i+1:]...)
			break
		}
	}
	
	globals.MutexExec.Unlock()
	slog.Info(fmt.Sprintf("## PID: %d - Desalojado por algoritmo SJF/SRT", pcbEXEC.PID))

	// Mover el proceso desalojado a READY
	globals.ColaReady = append(globals.ColaReady, pcbEXEC)

	for i, p := range globals.ColaReady {
		if p.PID == reemplazo.PID {
			globals.ColaReady = append(globals.ColaReady[:i], globals.ColaReady[i+1:]...)
			break
		}
	}

	RegistrarCambioEstado(reemplazo.PID, "READY", "EXEC")
	// Ejecutar el proceso de reemplazo
	ejecutarProceso(reemplazo)
	slog.Debug(fmt.Sprintf("Planificador de Corto Plazo: Proceso %d movido de READY a EXEC", reemplazo.PID))
}
