package globals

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
	ME  map[string]int `json:"me"`
	MT  map[string]float32 `json:"mt"`
	CODE string		 `json:"code"` // PATH de Archivo de pseudocodigo
	TAMANIO int		 `json:"size"` // TAMAÑO de proceso
}

var PID int = 0 // PID inicial

// Lista de estados de un proceso
var ListaDeEstados = [7]string{"NEW", "READY", "EXEC", "BLOCKED", "SUSP. READY", "SUSP. BLOCKED", "EXIT"}

// Colas de cada estado, contienen solo PID de los procesos
var ColaNew []PCB
var ColaReady []PCB
var ColaExec []PCB
var ColaBlocked []PCB
var ColaSuspReady []PCB
var ColaSuspBlocked []PCB

// Lista de procesos activos, contiene solo PID de los procesos
var ProcesosActivos []PCB

// Administracion de IO
var IOsActivas []int
var ProcesosUsandoIO []PCB             // Debe haber un slice por cada IO, contiene solo PID de los procesos
var ProcesosEsperandoIO []PCB         // Debe haber un slice por cada IO, contiene solo PID de los procesos

// Administracion de CPU
var CPUsActivas []int                  // TODO: Ver como se identifican las CPUs

// Administracion de Memoria
var MemoriaLibre bool = true		   // TODO: Debe consultar a memoria