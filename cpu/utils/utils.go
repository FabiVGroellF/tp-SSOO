package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func RegistrarCPU(ip string, puerto int, id int) {
    handshake := globals_structs.DatosCPU{
        Id:     id,
        Ip:     globals.CpuConfig.Ip_cpu,
        Puerto: globals.CpuConfig.Port_cpu,
    }

    body, err := json.Marshal(handshake)
    if err != nil {
        log.Fatalf("Error al codificar el handshake inicial: %v", err)
    }

    url := fmt.Sprintf("http://%s:%d/conectarCPU", ip, puerto)
    response := enviarPostRequest(url, body)

    defer response.Body.Close()
    validarRespuesta(response)

    log.Printf("CPU %d registrada en el kernel en %s:%d", id, ip, puerto)
}

// Función auxiliar para enviar una solicitud POST
func enviarPostRequest(url string, body []byte) *http.Response {
    response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
    if err != nil {
        log.Fatalf("Error al enviar la solicitud POST: %v", err)
    }
    return response
}

// Función auxiliar para validar la respuesta del servidor
func validarRespuesta(response *http.Response) {
    if response.StatusCode != http.StatusCreated {
        log.Fatalf("Error al registrar la CPU: %s", response.Status)
		os.Exit(1)
    }

    responseBody, err := io.ReadAll(response.Body)
    if err != nil {
        log.Fatalf("Error al leer la respuesta: %v", err)
    }

    log.Printf("Respuesta del kernel: %s, status: %s", responseBody, response.Status)
}