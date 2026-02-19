package main

import (
	"fmt"

	"github.com/ryuhosoy/go-system-trading-app/bitflyer"
	"github.com/ryuhosoy/go-system-trading-app/config"
	"github.com/ryuhosoy/go-system-trading-app/utils"
)

func main() {
	utils.LoggingSettings(config.Config.LogFile)
	apiClient := bitflyer.New(config.Config.ApiKey, config.Config.ApiSecret)
	fmt.Println(apiClient.GetBalance())
}
