package syscalls

import "github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"

func INIT_PROC() globals.PCB{
	// Inicializa el proceso
	pcb := globals.PCB{
		PID: 1,
		PC: 1,
		ME: map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
		MT: map[string]int{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
	}
	return pcb
}