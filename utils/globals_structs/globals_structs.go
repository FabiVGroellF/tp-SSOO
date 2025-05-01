package globals_structs

type Paquete struct {
	Datos map[string]interface{} `json:"-"`
}

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type ContactoIOaK struct { //información que manda IO a Kernel en el contacto inicial
	Nombre string `json:"nombre"` //primer caracter en mayúscula para hacerlos públicos, así distintos package puden usarlos
	Ip     string `json:"ip_io"`
	Puerto string `json:"port_io"`
}