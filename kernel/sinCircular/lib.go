package sinCircular

import "github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"





func MandarAExit(pid int, cpuId int, estaBloqueado bool) {
	syscalls.EXIT(pid, cpuId, estaBloqueado)
}