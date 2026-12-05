package diskmap

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// explorerSelect abre el Explorador con p seleccionado. La línea de comandos se arma a mano: el Explorador
// necesita /select,"ruta" y no entiende la forma "/select,ruta" (toda entre comillas) que usa Go cuando la
// ruta tiene espacios; en ese caso abría «Documentos».
func explorerSelect(p string) error {
	exe := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	if os.Getenv("SystemRoot") == "" {
		exe = "explorer.exe"
	}
	cmd := exec.Command(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: explorerArgs(exe, p)}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // el Explorador devuelve 1 aunque abra bien
	return nil
}
