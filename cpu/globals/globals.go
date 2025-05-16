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

type Instrucciones struct {
	Operación string `json:"operacion"`
	Argumentos []string `json:"argumentos"`
}

type Operaciones struct {
	NOOP string
	WRITE string
	READ string
	GOTO string
	IO string
	INIT_PROC string
	DUMP_MEMORY string
	EXIT string
}