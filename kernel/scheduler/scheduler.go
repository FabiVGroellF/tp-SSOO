package scheduler

import (
	"log"
	"sort"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"	
)

func PlanificadorLargoPlazo(pcb globals.PCB) {
	if globals.KernelConfig.Scheduler_algorithm == "FIFO" {
		for {
			globals.MutexNew.Lock()
			if len(globals.ColaNew) > 0 {
				pcb := globals.ColaNew[0]
				globals.ColaNew = globals.ColaNew[1:]
				globals.MutexReady.Lock()
				globals.ColaReady = append(globals.ColaReady, pcb)
				globals.MutexReady.Unlock()
				utils.InicializarProceso(pcb)
				log.Printf("Proceso %d movido de NEW a READY", pcb.PID)
			} else if len(globals.ColaNew) == 0 {
				log.Println("No hay procesos en NEW")
				utils.InicializarProceso(pcb)
			}
			globals.MutexNew.Unlock()
			time.Sleep(time.Millisecond * 500)
		}
	} else if globals.KernelConfig.Scheduler_algorithm == "PMCP" {
		for {
			sort.Slice(globals.ColaNew, func(i, j int) bool {
				return globals.ColaNew[i].TAMANIO < globals.ColaNew[j].TAMANIO
			})

		}
	} else {
		log.Fatal("Algoritmo de planificación no soportado")
	}
}

func PlanificadorCortoPlazo() {
	for {
		// globals.MutexReady.Lock()
		// if len(globals.ColaReady) > 0 && !globals.CPUOcupada {
		// 	pid := globals.ColaReady[0]
		// 	globals.ColaReady = globals.ColaReady[1:]
		// 	globals.CPUOcupada = true
		// 	globals.MutexReady.Unlock()

		// 	pcb := globals.Procesos[pid] 
		// 	go utils.EnviarACPU(pcb)

		// 	log.Printf("Proceso %d enviado a ejecución", pcb.PID)
		// } else {
		// 	globals.MutexReady.Unlock()
		// }
		time.Sleep(time.Millisecond * 300)
	}
}

func PlanificadorMedianoPlazo() int {
	return 0
}

// TODO: CPUOcupada y EnviarACPU