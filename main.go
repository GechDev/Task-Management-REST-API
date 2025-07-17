package main

import (
	"Task-Management-REST-API/router"
)

func main() {
	r := router.SetupRouter()
	r.Run(":8080")
}
