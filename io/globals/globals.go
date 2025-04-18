package globals


type Config struct {
	Ip_io   string `json:"ip_cpu"`
	Port_io string `json:"port_cpu"`
	Ip_ker   string `json:"ip_ker"`
	Port_ker string `json:"port_ker"`
	Log_level string `json:"log_level"`
}

var ClientConfig *Config