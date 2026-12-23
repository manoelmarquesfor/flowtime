package database

import (
	"path"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/constantes"

	"github.com/jmoiron/sqlx"
)

func Setup(config *config.Config) (*sqlx.DB, error) {
	pathDatabase := path.Join(
		constantes.DiretorioPathDatabase,
		config.Database.Name,
	)

	database, err := Conect(pathDatabase)
	if err != nil {
		return nil, err
	}

	if err := Migrate(database.DB); err != nil {
		return nil, err
	}

	return database, nil
}
