package main

import (
	"smaubp-go/configs"
	"smaubp-go/routers"
)

func main() {
	configs.InitDB()
	r := routers.SetupRouter()
	r.Run()
}
