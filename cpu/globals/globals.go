package globals

type Config struct {
	Port_cpu int `json:"port_cpu"`
	Ip_cpu   string `json:"ip_cpu"`
	Ip_mem   string `json:"ip_memory"`
	Port_mem int `json:"port_memory"`
	Ip_ker   string `json:"ip_kernel"`
	Port_ker int `json:"port_kernel"`
	Tlb_entries int    `json:"tlb_entries"`
	Tlb_replace string `json:"tlb_replacement"`
	Cache_entries int    `json:"cache_entries"`
	Cache_replace string `json:"cache_replacement"`
	Cache_delay int    `json:"cache_delay"`
	Log_level string `json:"log_level"`
}

var CpuConfig *Config

var CpuId *int

type OperacionHandler interface {
	Ejecutar(pc int, pid int, nombre string, argumentos []string) (int, error)
}

var Operaciones = map[string]OperacionHandler{}

type TLBEntry struct {
	Pagina      int
	Marco       int
	UltimoUso   int64 // para LRU
	OrdenLlegada int  // para FIFO
	Valido	  bool // Indica si la entrada es válida
}


type MMU struct {
	PageSize        int
	EntriesPerTable int
	Levels          int
	TLB             []TLBEntry
	TLBSize         int
	TLBAlgo         string
	OrdenActual     int
}

var Mmu *MMU

type PaginationConfig struct {
	Page_size  int    `json:"page_size"`
	Entries_per_page int    `json:"entries_per_page"`
	Number_of_levels int    `json:"number_of_levels"`
}

type WriteRequest struct {
	PID      int    `json:"pid"`
	Direccion int   `json:"direccion"`
	Datos    string `json:"datos"`
}

type ReadResponse struct {
	PID      int    `json:"pid"`
	Direccion int   `json:"direccion"`
	Datos    string `json:"datos"`
}

type EntradaCache struct {
	Pid int // PID del proceso
	Pagina     int
	Contenido  []byte
	DireccionFisica int // Dirección física en memoria
	Usado      bool
	Modificado bool
	Valido     bool
}

type CacheStruct struct {
	Entradas []EntradaCache
	Puntero int
}

var Cache *CacheStruct


