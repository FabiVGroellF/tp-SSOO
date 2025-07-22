package globals_structs

type Paquete struct {
	Datos map[string]interface{} `json:"-"`
}

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type DatosIO struct { //información que manda IO a Kernel en el contacto inicial
	Nombre string `json:"nombre"` //primer caracter en mayúscula para hacerlos públicos, así distintos package puden usarlos
	Ip     string `json:"ip_io"`
	Puerto int `json:"port_io"`
	Ocupado bool `json:"ocupado"` // Indica si el IO está ocupado o no
}

type DatosCPU struct { //información que manda CPU a Kernel en el contacto inicial
	Id int `json:"id"`
	Ip string `json:"ip_cpu"`
	Puerto int `json:"port_cpu"`
	Ocupado bool `json:"ocupado"` // Indica si la CPU está activa o no
}

type CicloInstruccionRequest struct {
    PID int `json:"pid"`
    PC  int `json:"pc"`
}

type Instrucciones struct {
	Operacion string `json:"operacion"`
	Argumentos []string `json:"argumentos"`
}

type SyscallRequest struct {
	PID int `json:"pid"`
	CpuId int `json:"cpu_id"`
	NombreSyscall string `json:"nombreSyscall"`
	Argumentos []string `json:"argumentos"`
}

type TrabajoIOFinalizado struct {
	PID int `json:"pid"`
	NombreIO string `json:"nombreIO"`
	PuertoIO int `json:"puertoIO"` // Puerto del IO que finalizó
}

type IODesconectada struct {
	Nombre string `json:"nombre"`
	Puerto int `json:"puerto"`
	Ip string `json:"ip"`
}

type TrabajoIO struct {
	PID int
	Tiempo int
}