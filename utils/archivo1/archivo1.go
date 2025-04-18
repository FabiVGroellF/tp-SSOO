package archivo1

type Paquete struct {
	Datos map[string]interface{} `json:"-"`
}

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}