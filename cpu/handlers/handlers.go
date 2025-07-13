package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

type NoopHandler struct{}
func (n NoopHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))
	return pc + 1, nil
}

type ReadHandler struct{}
func (r ReadHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	// TODO LOG “PID: <PID> - Acción: <LEER / ESCRIBIR> - Dirección Física: <DIRECCION_FISICA> - Valor: <VALOR LEIDO / ESCRITO>”.
	fmt.Printf("Ejecutando %s 2 \n", nombre)
	direccion := utils.ConvertirAInt(args[0])
	tamaño := utils.ConvertirAInt(args[1])

	url := fmt.Sprintf("http://%s:%d/leer?pid=%d&direccion=%d&tamaño=%d", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, pid, direccion, tamaño)
	response := utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al leer de memoria: %s", response.Status))
		return pc, fmt.Errorf("error al leer de memoria")
	}

	var resp globals.ReadResponse
	if err := json.NewDecoder(response.Body).Decode(&resp); err != nil {
		slog.Error("Error al decodificar la respuesta de lectura", slog.String("error", err.Error()))
		return pc, fmt.Errorf("error al decodificar la respuesta de lectura")
	}
	fmt.Printf("Valor leído: %s\n", resp.Datos)
	return pc + 1, nil
}

type WriteHandler struct{}
func (w WriteHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	// TODO LOG “PID: <PID> - Acción: <LEER / ESCRIBIR> - Dirección Física: <DIRECCION_FISICA> - Valor: <VALOR LEIDO / ESCRITO>”.
	direccion := utils.ConvertirAInt(args[0])

	body := globals.WriteRequest{
		PID: pid,
		Direccion: direccion,
		Datos: args[1],
	}
	bodyJson := utils_globales.ConvertirAJson(body)

	url := fmt.Sprintf("http://%s:%d/escribir", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem)
	response := utils_globales.EnviarPostRequest(url, bodyJson)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al escribir en memoria: %s", response.Status))
		return pc, fmt.Errorf("error al escribir en memoria")
	}
	return pc + 1, nil
}

type GotoHandler struct{}
func (g GotoHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”. 
	if len(args) != 1 {
		return pc,fmt.Errorf("GOTO")
	}
	nuevoPC, err := strconv.Atoi(args[0])
	if err != nil {
		return pc, fmt.Errorf("GOTO")
	}
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args[0]))
	return nuevoPC, nil
}

type IOHandler struct{}
func (io IOHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))

	syscallRequest := globals_structs.SyscallRequest{
		PID:     pid,
		NombreSyscall: "IO",
		Argumentos: args,
	}

	body, err := json.Marshal(syscallRequest)
    if err != nil {
		slog.Error("Error al codificar el handshake inicial", slog.String("error", err.Error()))
    }


	url := fmt.Sprintf("http://%s:%d/conectarCPU", globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker)
    response := utils_globales.EnviarPostRequest(url, body)
	defer response.Body.Close()

	return pc + 1 , nil
}

type InitProcHandler struct{}
func (ip InitProcHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))
	return pc + 1, nil
}

type DumpMemoryHandler struct{}
func (dm DumpMemoryHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))
	return pc + 1, nil
}

type ExitHandler struct{}
func (e ExitHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	// TODO “## PID: <PID> - Ejecutando: <INSTRUCCION> - <PARAMETROS>”.
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))
	return pc + 1, nil
}