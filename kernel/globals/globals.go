package globals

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

type PCB struct {
	PID int `json:"pid"`
	PC int `json:"pc"`
	ME map[string]int `json:"me"`
	MT map[string]int `json:"mt"` 
}


