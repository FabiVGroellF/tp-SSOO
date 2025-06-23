package globals

import (
	"sync"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)
// Estructura para datos de configuración del kernel
type Config struct {
	Ip_mem                  string  `json:"ip_memory"`
	Port_mem                int     `json:"port_memory"`
	Scheduler_algorithm     string  `json:"scheduler_algorithm"`
	Ready_ingress_algorithm string  `json:"ready_ingress_algorithm"`
	Alpha                   float32 `json:"alpha"`
	Suspension_time         int     `json:"suspension_time"`
	Log_level               string  `json:"log_level"`
	Port_ker                int     `json:"port_kernel"`
	Ip_ker                  string  `json:"ip_kernel"`
}

var KernelConfig *Config

// Estructura para datos del PCB
type PCB struct {
	PID int            `json:"pid"`
	PC  int            `json:"pc"`
	Estado string      `json:"estado"`
	ME  map[string]int `json:"me"`
	MT  map[string]int `json:"mt"`
}

var PID int = 0 // PID inicial

// Lista de estados de un proceso
var ListaDeEstados = [7]string{"NEW", "READY", "EXEC", "BLOCKED", "SUSP. READY", "SUSP. BLOCKED", "EXIT"}

// Colas de cada estado, contienen solo PID de los procesos
var ColaNew []int
var ColaReady []int
var ColaExec []int
var ColaBlocked []int
var ColaSuspReady []int
var ColaSuspBlocked []int

// Locks para sincronizacion
var MutexNew sync.Mutex
var MutexReady sync.Mutex
var MutexExec sync.Mutex
var MutexBlocked sync.Mutex

// Lista de procesos activos, contiene solo PID de los procesos
var ProcesosActivos []int

// Mapa de todos los procesos en el sistema
var Procesos = make(map[int]PCB)

// Administracion de IO
var IOsActivas []int
var ProcesosUsandoIO []int             // Debe haber un slice por cada IO, contiene solo PID de los procesos
var ProcesosEsperandoIO []int          // Debe haber un slice por cada IO, contiene solo PID de los procesos

// Administracion de CPU
var CPUsActivas []globals_structs.DatosCPU

// Administracion de Memoria
var MemoriaLibre bool = true		   // TODO: Debe consultar a memoria

type PseudocodigoRequest struct {
    PID          int           `json:"pid"`
    Instrucciones []globals_structs.Instrucciones `json:"instrucciones"`
}