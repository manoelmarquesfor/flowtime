package constantes

import (
	"errors"
	"log"
	"os"
)

const (
	DiretorioTemp         string      = "./temp"
	DiretorioPathDatabase string      = "./data"
	PERMISSAO             os.FileMode = 0o755
)

func init() {
	carregarInit()
}

func carregarInit() {
	diretorios := []string{
		DiretorioTemp,
		DiretorioPathDatabase,
	}

	for _, dir := range diretorios {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			err := os.MkdirAll(dir, PERMISSAO)
			if err != nil && !errors.Is(err, os.ErrExist) {
				log.Fatal(err)
			}
		}
	}
}
