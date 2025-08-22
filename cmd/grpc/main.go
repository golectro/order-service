package main

import (
	"golectro-order/internal/command"
	"golectro-order/internal/config"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)

	if !command.NewCommandExecutor(viperConfig, db).Execute(log) {
		return
	}

	config.StartGRPC(viperConfig, db, validate, log)
}
