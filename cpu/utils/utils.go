package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func RegistrarCPU(ip string, puerto int, id int) {
    handshake := globals_structs.DatosCPU{
        Id:     id,
        Ip:     globals.CpuConfig.Ip_cpu,
        Puerto: globals.CpuConfig.Port_cpu,
		Ocupado: false, 
    }

    body, err := json.Marshal(handshake)
    if err != nil {
        log.Fatalf("Error al codificar el handshake inicial: %v", err)
    }

    url := fmt.Sprintf("http://%s:%d/conectarCPU", ip, puerto)
    response := utils_globales.EnviarPostRequest(url, body)

    defer response.Body.Close()
    validarRespuesta(response)

    slog.Debug(fmt.Sprintf("CPU %d registrada en el kernel en %s:%d", id, ip, puerto))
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

    slog.Debug(fmt.Sprintf("Respuesta del kernel: %s, status: %s", responseBody, response.Status))
}


func fetch(pc int, pid int) (globals_structs.Instrucciones, error) {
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
	slog.Info(fmt.Sprintf("## PID: %d - FETCH - Program Counter: %d", pid, pc))
	slog.Debug(fmt.Sprintf("Instrucción obtenida: %s con argumentos: %v", instr.Operacion, instr.Argumentos))
	return instr, nil
}

func decode(instr *globals_structs.Instrucciones, pid int) (globals.OperacionHandler, error) {
	handler, ok := globals.Operaciones[instr.Operacion]
	slog.Debug(fmt.Sprintf("Decodificando instrucción: %s con argumentos: %v", instr.Operacion, instr.Argumentos))
	if !ok {
		return nil, fmt.Errorf("instrucción '%s' no soportada", instr.Operacion)
	}

	if instr.Operacion == "READ" || instr.Operacion == "WRITE" {
		dirLogica, err := strconv.Atoi(instr.Argumentos[0])
		if err != nil {
			return nil, fmt.Errorf("dirección lógica inválida: %v", err)
		}
		slog.Debug(fmt.Sprintf("Dirección lógica: %d \n", dirLogica))

		// Traducir con la MMU
		marco, desplazamiento, estaEnCache := ObtenerMarco(dirLogica, pid)
		dirFisica := marco*globals.Mmu.PageSize + desplazamiento

		instr.Argumentos = append(instr.Argumentos, strconv.Itoa(dirFisica))
		instr.Argumentos = append(instr.Argumentos, strconv.Itoa(estaEnCache))
	}

	return handler, nil
}

func execute(handler globals.OperacionHandler, instr globals_structs.Instrucciones, pid int, pc int) (int, error) {
	slog.Debug(fmt.Sprintf("Ejecutando instrucción: %s con argumentos: %v", instr.Operacion, instr.Argumentos))
	nuevoPC, err := handler.Ejecutar(pc, pid, instr.Operacion ,instr.Argumentos)
	if err != nil {
		return 0, fmt.Errorf("error al ejecutar la instrucción: %v", err)
	}
	time.Sleep(time.Millisecond * 2000)
	return nuevoPC, nil
}

func ConvertirAInt(valor string) int {
	num, err := strconv.Atoi(valor)
	if err != nil {
		log.Fatalf("Error al convertir el valor '%s' a entero: %v", valor, err)
	}
	return num
}