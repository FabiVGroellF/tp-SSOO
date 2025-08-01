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
        fmt.Println("Uso: go run update_memoria_ip.go <nueva_ip>")
        os.Exit(1)
    }
    newIP := os.Args[1]

    if net.ParseIP(newIP) == nil {
        fmt.Println("IP inválida")
        os.Exit(1)
    }

    err := filepath.WalkDir("memoria/utils", func(path string, d os.DirEntry, err error) error {
        if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
            return nil
        }
        return updateFile(path, newIP)
    })
    if err != nil {
        fmt.Println("Error recorriendo archivos:", err)
        os.Exit(1)
    }

    fmt.Println("Todos los archivos de configuración de Memoria fueron actualizados con la IP", newIP)
}
