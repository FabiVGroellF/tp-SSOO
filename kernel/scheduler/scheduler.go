package scheduler

import (
	"log/slog"
	"os"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
)



func PlanificadorLargoPlazo() {
	switch globals.KernelConfig.Ready_ingress_algorithm {
	case "FIFO":
		utils.FifoLargoPlazo()
	case "PMCP":
		utils.PmcpLargoPlazo()
	default:
		slog.Error("Algoritmo de planificación no soportado")
		os.Exit(1)
	}
}

func PlanificadorCortoPlazo() {
	switch globals.KernelConfig.Scheduler_algorithm {
	case "FIFO":
		utils.FifoCortoPlazo()
	case "SJF":
		utils.SjfCortoPlazo()
	case "SRT":
		utils.SrtCortoPlazo()
	default:
		slog.Error("Algoritmo de planificación no soportado")
		os.Exit(1)
	}
}

// func PlanificadorMedianoPlazo() {
// 	for {
// 		<- globals.CanalColaSuspReady
// 		if len(globals.ColaSuspReady) > 0 {
// 			globals.MutexNew.Lock()

// 			globals.MutexSuspReady.Lock()
// 			utils.CambiarSuspReadyAReady()
// 			globals.MutexSuspReady.Unlock()

// 			globals.MutexNew.Unlock()

// 			globals.CanalColaReady <- 1 // Notificar que hay un nuevo proceso en READY
// 		}
// 	}
// }