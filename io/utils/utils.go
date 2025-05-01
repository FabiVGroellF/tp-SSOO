package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	io_globals "github.com/sisoputnfrba/tp-golang/io/globals"
	globals "github.com/sisoputnfrba/tp-golang/utils/globals"
)

func InitConfiguracion(filepath string) *io_globals.Config {
	// Inicializa la configuración del sistema
	var Configuracion *io_globals.Config

	configFile, err := os.Open(filepath)
	if err != nil {
		log.Fatalf("Error al abrir el archivo de configuración: %v", err)
	}

	defer configFile.Close()
	decoder := json.NewDecoder(configFile)
	decoder.Decode(&Configuracion)

	return Configuracion
}

func EnviarMensaje(ip string, puerto int, mensajeTXT string) {
	// Crear el mensaje a enviar
	mensaje := globals.Mensaje{Mensaje: mensajeTXT}
	body, err := json.Marshal(mensaje)
	if err != nil {
		log.Fatalf("Error al codificar el mensaje: %v", err)
	}

	// Enviar el mensaje a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%v/recibir_mensaje", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el mensaje: %v", err)
	}
	defer response.Body.Close()

	// Leer la respuesta del servidor
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	}

	// Log de la respuesta
	log.Printf("Mensaje enviado a %s:%v, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}

/*func EnviarContactoInicial(ip string, puerto string, nombreIO string) {
	// Crear el handshake inicial a enviar
	handshake := archivo1.ContactoIOaK{
		Nombre: nombreIO,
		Ip: globals.ClientConfig.Ip_io,
		Puerto: globals.ClientConfig.Port_io}
	body, err := json.Marshal(handshake)
	if err != nil {
		log.Fatalf("Error al codificar el handshake inicial: %v", err)
	}

	// Enviar el handshake inicial a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%s/kernel/registrarIO", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el handshake inicial: %v", err)
	}
	defer response.Body.Close()

	// Leer la respuesta del servidor
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	}

	// Log de la respuesta
	log.Printf("Mensaje enviado a %s:%s, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}*/
