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
	Initial_estimate        int     `json:"initial_estimate"`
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
	ME  map[string]int `json:"me"`
	MT  map[string]int64 `json:"mt"`
	CODE string		 `json:"code"` // PATH de Archivo de pseudocodigo
	TAMANIO int		 `json:"size"` // TAMAÑO de proceso
	CPUid int      `json:"cpu_id"` // ID de CPU asignada
}

var PID int = 0 // PID inicial
var EstadoActualTimestamps = make(map[int]map[string]int64)

// Colas de cada estado, contienen solo PID de los procesos
var ColaNew []PCB
var ColaReady []PCB
var ColaExec []PCB
var ColaBlocked []PCB
var ColaSuspReady []PCB
var ColaSuspBlocked []PCB

// Mutex para sincronizacion
var MutexNew sync.Mutex
var MutexReady sync.Mutex
var MutexExec sync.Mutex
var MutexBlocked sync.Mutex
var MutexSuspReady sync.Mutex
var MutexSuspBlocked sync.Mutex
var MutexSJFQueue sync.Mutex
// Mutex CPUs
var MutexCPUsControl sync.Mutex
var MutexCpusActivas sync.Mutex
// Mutex procesos
var MutexPCB sync.Mutex
var MutexIOs sync.Mutex
// Mutex Bloqueados
var MutexBlockedControl sync.Mutex

var MutexTimestamps sync.Mutex

var MutexEsperandoMemoria sync.Mutex
var MutexRafagaCPU sync.Mutex

var MutexesCPU map[int]*sync.Mutex

// Semaforos para sincronizacion
var CanalColaNew = make(chan int, 1)						// NO TOCAR
var CanalColaReady = make(chan int)
var CanalMemoriaLibre = make(chan bool)
var CanalEXIT = make(chan int)
var CanalColaSuspReady = make(chan int)

var CanalesCPUsControl = make(map[int]*CPUControl)
var CanalesBlockedControl = make(map[int]*BlockedControl)

// Lista de procesos activos, contiene solo PID de los procesos TODO: BORRAR?
var ProcesosActivos []PCB

// Mapa de todos los procesos en el sistema TODO: implementar mutex
var Procesos = make(map[int]PCB)

// Administracion de IO
var IOsActivas []globals_structs.DatosIO 
var ProcesosUsandoIO = make(map[int]int)          
var ProcesosEsperandoIO = make(map[string][]globals_structs.TrabajoIO)


// Administracion de CPU
var CPUsActivas []globals_structs.DatosCPU

// Administracion de Memoria
 // Canal para notificar a los procesos que han finalizado

type PseudocodigoRequest struct {
    PID          int           `json:"pid"`
    NombreProceso string `json:"nombre_proceso"`
}

type CPUControl struct {
    StopChan chan bool
}

type BlockedControl struct {
	StopChan chan bool
}

type SJFStruct struct {
	PID int
	EstimacionAnterior int64
	RafagaCPU int64
	EstimadoSiguiente int64
}

var SJFQueue = make(map[int]SJFStruct)

var RafagaCPU = make(map[int]int64)

var EsperandoMemoria bool = false
