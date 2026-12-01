package main

import (
	"github.com/Adityadangi14/keyp"
	"go.uber.org/zap"
)

func main() {
	config, err := keyp.LoadConfig()
	if err != nil {
		zap.Error(err)
	}
}
