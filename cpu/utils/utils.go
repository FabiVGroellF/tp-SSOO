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
func EnviarPostRequest(url string, body []byte) *http.Response {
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

func CicloInstruccion(w http.ResponseWriter, request *http.Request) {

	decoder := json.NewDecoder(request.Body)
	var req globals_structs.CicloInstruccionRequest
	err := decoder.Decode(&req)
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	// FETCH
	instr, err :=fetch(req.PC, req.PID)
	if err != nil {
		http.Error(w, "Error en fetch: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// DECODE
	handler, err := decode(instr)
	if err != nil {
		http.Error(w, "Error en decode: "+err.Error(), http.StatusBadRequest)
		return
	}

	// EXECUTE
	nuevoPC, err := execute(handler, instr, req.PID, req.PC)
	if err != nil {
		http.Error(w, "Error en execute: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// RESPUESTA
	resp := map[string]interface{}{
		"pid":      req.PID,
		"nuevo_pc": nuevoPC,
		"estado":   "OK",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)


}

func fetch(pc int, pid int) (globals_structs.Instrucciones, error) {

	// TODO: LOG Fetch Instrucción: “## PID: <PID> - FETCH - Program Counter: <PROGRAM_COUNTER>”.
	url := fmt.Sprintf("http://%s:%d/instruccion?pid=%d&pc=%d", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, pid, pc)
	resp, err := http.Get(url)
	if err != nil {
		return globals_structs.Instrucciones{}, err
	}
	defer resp.Body.Close()

	var instr globals_structs.Instrucciones
	if err := json.NewDecoder(resp.Body).Decode(&instr); err != nil {
		return globals_structs.Instrucciones{}, err
	}

	return instr, nil
}

func decode(instr globals_structs.Instrucciones) (globals.OperacionHandler, error) {
	handler, ok := globals.Operaciones[instr.Operacion]
	if !ok {
		return nil, fmt.Errorf("instrucción '%s' no soportada", instr.Operacion)
	}
	return handler, nil
}

func execute(handler globals.OperacionHandler, instr globals_structs.Instrucciones, pid int, pc int) (int, error) {
	nuevoPC, err := handler.Ejecutar(pid, pc, instr.Operacion ,instr.Argumentos)
	if err != nil {
		return 0, fmt.Errorf("error al ejecutar la instrucción: %v", err)
	}
	return nuevoPC, nil
}