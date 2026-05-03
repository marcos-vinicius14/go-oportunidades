package main

import (
	"github.com/marcos-vinicius14/go-oportunidades/config"
	r "github.com/marcos-vinicius14/go-oportunidades/router"
)

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")

	err := config.Init()

	if err != nil {
		logger.Errorf("Config initialization error: %v", err)
		return
	}

	r.SetupRouter()
}
