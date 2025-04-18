package globals


type Config struct {
	Ip_cpu   string `json:"ip_cpu"`
	Port_cpu string `json:"port_cpu"`
	Ip_ker   string `json:"ip_kernel"`
	Port_ker string `json:"port_kernel"`
	Ip_mem   string `json:"ip_memory"`
	Port_mem string `json:"port_memory"`
	Tlb_entries int    `json:"tlb_entries"`
	Tlb_replace string `json:"tlb_replacement"`
	Cache_entries int    `json:"cache_entries"`
	Cache_replace string `json:"cache_replacement"`
	Cache_delay int    `json:"cache_delay"`
	Log_level string `json:"log_level"`
}

var ClientConfig *Config