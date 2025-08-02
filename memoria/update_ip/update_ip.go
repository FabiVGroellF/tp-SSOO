package main

import (
    "encoding/json"
    "fmt"
    "net"
    "os"
    "path/filepath"
)

type MemoriaConfig struct {
    PortMemory     int    `json:"port_memory"`
    IPMemory       string `json:"ip_memory"`
    MemorySize     int    `json:"memory_size"`
    PageSize       int    `json:"page_size"`
    EntriesPerPage int    `json:"entries_per_page"`
    NumberOfLevels int    `json:"number_of_levels"`
    MemoryDelay    int    `json:"memory_delay"`
    SwapfilePath   string `json:"swapfile_path"`
    SwapDelay      int    `json:"swap_delay"`
    LogLevel       string `json:"log_level"`
    DumpPath       string `json:"dump_path"`
    ScriptsPath    string `json:"scripts_path"`
}

func updateFile(path string, newIP string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("error leyendo %s: %v", path, err)
    }

    var cfg MemoriaConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
        return fmt.Errorf("error parseando %s: %v", path, err)
    }

    cfg.IPMemory = newIP

    updated, err := json.MarshalIndent(cfg, "", "    ")
    if err != nil {
        return fmt.Errorf("error serializando JSON para %s: %v", path, err)
    }

    if err := os.WriteFile(path, updated, 0644); err != nil {
        return fmt.Errorf("error escribiendo %s: %v", path, err)
    }

    fmt.Println("IP actualizada en:", path)
    return nil
}

func main() {
    if len(os.Args) != 2 {
        fmt.Println("Uso: go run update_ip.go <nueva_ip>")
        os.Exit(1)
    }

    newIP := os.Args[1]
    if net.ParseIP(newIP) == nil {
        fmt.Println("IP inválida:", newIP)
        os.Exit(1)
    }

    // Obtener baseDir actual
    baseDir, err := os.Getwd()
    if err != nil {
        fmt.Println("Error al obtener el directorio:", err)
        os.Exit(1)
    }

    // Construir ruta relativa a kernel/utils (puedes cambiar "kernel" por "cpu", "memoria", etc.)
    utilsPath := filepath.Join(baseDir, "utils")

    if _, err := os.Stat(utilsPath); os.IsNotExist(err) {
        fmt.Println("Directorio no encontrado:", utilsPath)
        os.Exit(1)
    }

    walkFn := func(path string, d os.DirEntry, err error) error {
        if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
            return nil
        }
        return updateFile(path, newIP)
    }

    err = filepath.WalkDir(utilsPath, walkFn)
    if err != nil {
        fmt.Println("Error al recorrer archivos:", err)
        os.Exit(1)
    }

    fmt.Println("IPs actualizadas correctamente en", utilsPath)
}
