package globals

import "time"


type Config struct {
	Ip_io   string `json:"ip_io"`
	Port_io int `json:"port_io"`
	Ip_ker   string `json:"ip_kernel"`
	Port_ker int `json:"port_kernel"`
	Log_level string `json:"log_level"`
}

var IoConfig *Config

type TrabajoIO struct {
	PID int
	Tiempo time.Duration
}