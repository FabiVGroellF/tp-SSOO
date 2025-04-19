package globals


type Config struct {
	Ip_cpu   string `json:"ip_cpu"`
	Port_cpu int `json:"port_cpu"`
	Ip_ker   string `json:"ip_kernel"`
	Port_ker int `json:"port_kernel"`
	Ip_mem   string `json:"ip_memory"`
	Port_mem int `json:"port_memory"`
}

var ClientConfig *Config