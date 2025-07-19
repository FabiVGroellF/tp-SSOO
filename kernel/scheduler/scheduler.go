package scheduler

import (
	"log"
	"log/slog"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
)



func PlanificadorLargoPlazo() {
	
	if globals.KernelConfig.Ready_ingress_algorithm == "FIFO" {
		utils.FifoLargoPlazo()
	} else if globals.KernelConfig.Ready_ingress_algorithm == "PMCP" {
		utils.PmcpLargoPlazo()
	} else {
		log.Fatal("Algoritmo de planificación no soportado")
	}
}

func PlanificadorCortoPlazo() {
	if globals.KernelConfig.Scheduler_algorithm == "FIFO" {
		utils.FifoCortoPlazo()
	} else if globals.KernelConfig.Scheduler_algorithm == "SJF" {
		utils.SjfCortoPlazo()
	} else if globals.KernelConfig.Scheduler_algorithm == "SRT" {
		utils.SrtCortoPlazo()
	} else {
		slog.Error("Algoritmo de planificación no soportado")
	}
}

func PlanificadorMedianoPlazo() {
	for {
		if len(globals.ColaSuspReady) > 0 {
			globals.MutexNew.Lock()

			globals.MutexSuspReady.Lock()
			utils.CambiarSuspReadyAReady()
			globals.MutexSuspReady.Unlock()

			globals.MutexNew.Unlock()

			globals.CanalColaReady <- 1 // Notificar que hay un nuevo proceso en READY
		}
		time.Sleep(500 * time.Millisecond)
	}
}
