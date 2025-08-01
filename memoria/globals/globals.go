package globals

import (
	"sync"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

type Config struct {
	Port_memory int `json:"port_memory"`
	Ip_memory  string `json:"ip_memory"`
	Memory_size int    `json:"memory_size"`
	Page_size  int    `json:"page_size"`
	Entries_per_page int    `json:"entries_per_page"`
	Number_of_levels int    `json:"number_of_levels"`
	Memory_delay int    `json:"memory_delay"`
	Swapfile_path string `json:"swapfile_path"`
	Swap_delay int    `json:"swap_delay"`
	Log_level string `json:"log_level"`
	Dump_path string `json:"dump_path"`
	Script_path string `json:"scripts_path"`
}

type Metrics struct {
	Acceso_a_tablas int `json:"acceso_a_tablas"`
	Instrucciones_solicitadas int `json:"instrucciones_solicitadas"`
	Bajadas_a_swap int `json:"bajadas_a_swap"`
	Subidas_a_memoria int `json:"subidas_a_memoria"`
	Lecturas_a_memoria int `json:"lecturas_a_memoria"`
	Escrituras_a_memoria int `json:"escrituras_a_memoria"`
}

// “## PID: <PID> - Proceso Destruido - Métricas - Acc.T.Pag: <ATP>; Inst.Sol.: <Inst.Sol.>; SWAP: <SWAP>; Mem.Prin.: <Mem.Prin.>; Lec.Mem.: <Lec.Mem.>; Esc.Mem.: <Esc.Mem.>”

var MutexMetricas sync.Mutex
var MutexPseudocode sync.Mutex
var MutexFrames sync.Mutex
var MutexTablasDePaginas sync.Mutex
var MutexSwap sync.Mutex

var MemoriaConfig *Config

var Memoria []byte
var Frames []byte

var MemoriaLibre bool = true 

type PseudocodigoRequest struct {
    PID          int           `json:"pid"`
    NombreProceso string `json:"nombre_proceso"`
}

var PseudocodeTable = make(map[int][]globals_structs.Instrucciones)

type PaginationConfig struct {
	Page_size  int    `json:"page_size"`
	Entries_per_page int    `json:"entries_per_page"`
	Number_of_levels int    `json:"number_of_levels"`
}

var TablasDePaginasPorProceso = make(map[int]*TablaDePagina)

type TablaDePagina struct {
	TablaRaiz *TablaNivel
}

type TablaNivel struct {
	Entradas []EntradaTabla
}

type EntradaTabla struct {
	EsUltimoNivel bool
	Marco         int
	Siguiente     *TablaNivel
}

type ProcesoInfo struct {
	PID int 
	FrameNecesarios int
}

var InfoProcesos = make(map[int]*ProcesoInfo)

var Swap []byte
var ListaBloques []BloqueStruct

type BloqueStruct struct {
	FrameSwap int
	PID int
	SalioDeSwap bool
}

type Metricas struct {
	AccesoATablas int `json:"acceso_a_tablas"`
	InstruccionesSolicitadas int `json:"instrucciones_solicitadas"`
	BajadasASwap int `json:"bajadas_a_swap"`
	SubidasAMemoria int `json:"subidas_a_memoria"`
	LecturasAMemoria int `json:"lecturas_a_memoria"`
	EscriturasAMemoria int `json:"escrituras_a_memoria"`
}

var MetricasPorProceso = make(map[int]Metricas)




