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
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args[:2]))
	direccion := utils.ConvertirAInt(args[2])
	tamaño := utils.ConvertirAInt(args[1])
	estaEnCache := args[3] // Este argumento es el resultado de la función EstaEnCache

	if estaEnCache == "1" {
		// Leer desde la cache
		cacheContenido, direccion, pagina := utils.LeerCache(args[0], tamaño)
		if cacheContenido == nil {
			slog.Error(fmt.Sprintf("Error al leer desde la cache: Página %d no encontrada", pagina))
			return pc + 1, fmt.Errorf("error al leer desde la cache")
		}
		slog.Info(fmt.Sprintf("PID: %d - Acción: Leer - Dirección Física:  %d - Valor: %s", pid, direccion, cacheContenido))
		return pc + 1, nil
	}

	pageAddr := direccion - (direccion % globals.Mmu.PageSize)
    // Get the whole page content
    urlPage := fmt.Sprintf("http://%s:%d/leer?pid=%d&direccion=%d&tamaño=%d", 
                        globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, 
                        pid, pageAddr, globals.Mmu.PageSize)
    respPage := utils_globales.EnviarGetRequest(urlPage)
    defer respPage.Body.Close()
    
    if respPage.StatusCode != http.StatusOK {
        slog.Error(fmt.Sprintf("Error al leer página de memoria: %s", respPage.Status))
        return pc, fmt.Errorf("error al leer página de memoria")
    }
    
    var respPageData globals.ReadResponse
    if err := json.NewDecoder(respPage.Body).Decode(&respPageData); err != nil {
        slog.Error("Error al decodificar página completa", slog.String("error", err.Error()))
        return pc, fmt.Errorf("error al decodificar página")
    }
    
    // Insert the whole page into cache
    utils.InsertarPaginaACache(strconv.Itoa(pageAddr), []byte(respPageData.Datos), pageAddr, pid)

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

	slog.Info(fmt.Sprintf("PID: %d - Acción: Leer - Dirección Física: %s - Valor: %s", pid, args[2], resp.Datos))
	return pc + 1, nil
}

type WriteHandler struct{}
func (w WriteHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args[:2]))
	
	direccion := utils.ConvertirAInt(args[2])
	estaEnCache := args[3]
	if estaEnCache == "1" {
		// Escribir en la cache
		direccion := utils.EscribirCache(args[0], args[1])
		if direccion == -1 {
			slog.Error("Error al escribir en la cache: Página no encontrada")
			return pc + 1, fmt.Errorf("error al escribir en la cache")
		}
		slog.Info(fmt.Sprintf("PID: %d - Acción: ESCRIBIR - Dirección Física: %d - Valor: %s", pid, direccion, args[1]))
		return pc + 1, nil
	}
	pageAddr := direccion - (direccion % globals.Mmu.PageSize)
    
    // Get the whole page content
    urlPage := fmt.Sprintf("http://%s:%d/leer?pid=%d&direccion=%d&tamaño=%d", 
                        globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, 
                        pid, pageAddr, globals.Mmu.PageSize)
    respPage := utils_globales.EnviarGetRequest(urlPage)
    defer respPage.Body.Close()
    
    if respPage.StatusCode != http.StatusOK {
        slog.Error(fmt.Sprintf("Error al leer página de memoria: %s", respPage.Status))
        return pc, fmt.Errorf("error al leer página de memoria")
    }
    
    var respPageData globals.ReadResponse
    if err := json.NewDecoder(respPage.Body).Decode(&respPageData); err != nil {
        slog.Error("Error al decodificar página completa", slog.String("error", err.Error()))
        return pc, fmt.Errorf("error al decodificar página")
    }
    
    // Insert the whole page into cache
    utils.InsertarPaginaACache(strconv.Itoa(pageAddr), []byte(respPageData.Datos), pageAddr, pid)

	slog.Info(fmt.Sprintf("PID: %d - Acción: ESCRIBIR - Dirección Física: %s - Valor: %s", pid, args[2], args[1]))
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
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))

	syscallRequest := globals_structs.SyscallRequest{
		PID:     pid,
		CpuId:  *globals.CpuId,
		NombreSyscall: "IO",
		Argumentos: args,
	}

	body, err := json.Marshal(syscallRequest)
    if err != nil {
		slog.Error("Error al codificar el handshake inicial", slog.String("error", err.Error()))
    }


	url := fmt.Sprintf("http://%s:%d/syscalls", globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker)
    response := utils_globales.EnviarPostRequest(url, body)
	defer response.Body.Close()

	return pc + 1 , nil
}

type InitProcHandler struct{}
func (ip InitProcHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))

	syscallRequest := globals_structs.SyscallRequest{
		PID:     pid,
		CpuId:  *globals.CpuId,
		NombreSyscall: nombre,
		Argumentos: args,
	}

	body, err := json.Marshal(syscallRequest)
    if err != nil {
		slog.Error("Error al codificar el handshake inicial", slog.String("error", err.Error()))
    }


	url := fmt.Sprintf("http://%s:%d/syscalls", globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker)
    response := utils_globales.EnviarPostRequest(url, body)
	defer response.Body.Close()

	return pc + 1 , nil
}

type DumpMemoryHandler struct{}
func (dm DumpMemoryHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))

	syscallRequest := globals_structs.SyscallRequest{
		PID:     pid,
		CpuId:  *globals.CpuId,
		NombreSyscall: nombre,
		Argumentos: args,
	}

	body, err := json.Marshal(syscallRequest)
    if err != nil {
		slog.Error("Error al codificar el handshake inicial", slog.String("error", err.Error()))
    }


	url := fmt.Sprintf("http://%s:%d/syscalls", globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker)
    response := utils_globales.EnviarPostRequest(url, body)
	defer response.Body.Close()

	return pc + 1, nil
}

type ExitHandler struct{}
func (e ExitHandler) Ejecutar(pc int, pid int, nombre string, args []string) (int, error) {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", pid, nombre, args))

	syscallRequest := globals_structs.SyscallRequest{
		PID:     pid,
		CpuId:  *globals.CpuId,
		NombreSyscall: nombre,
		Argumentos: args,
	}

	body, err := json.Marshal(syscallRequest)
    if err != nil {
		slog.Error("Error al codificar el handshake inicial", slog.String("error", err.Error()))
    }


	url := fmt.Sprintf("http://%s:%d/syscalls", globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker)
    response := utils_globales.EnviarPostRequest(url, body)
	defer response.Body.Close()

	return pc + 1 , nil
}