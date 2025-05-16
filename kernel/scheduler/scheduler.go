package scheduler

import (
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"log"
	"time"
)

func PlanificadorLargoPlazo() {
	for {
		globals.MutexNew.Lock()
		if len(globals.ColaNew) > 0 {
			pid := globals.ColaNew[0]
			globals.ColaNew = globals.ColaNew[1:]
			globals.MutexReady.Lock()
			globals.ColaReady = append(globals.ColaReady, pid)
			globals.MutexReady.Unlock()
			log.Printf("Proceso %d movido de NEW a READY", pid)
		}
		globals.MutexNew.Unlock()
		time.Sleep(time.Millisecond * 500)
	}
}

func PlanificadorCortoPlazo() {
	for {
		globals.MutexReady.Lock()
		if len(globals.ColaReady) > 0 && !globals.CPUOcupada {
			pid := globals.ColaReady[0]
			globals.ColaReady = globals.ColaReady[1:]
			globals.CPUOcupada = true
			globals.MutexReady.Unlock()

			pcb := globals.Procesos[pid] 
			go utils.EnviarACPU(pcb)

			log.Printf("Proceso %d enviado a ejecución", pcb.PID)
		} else {
			globals.MutexReady.Unlock()
		}
		time.Sleep(time.Millisecond * 300)
	}
}

// TODO: CPUOcupada y EnviarACPU