package main

import (
	"Album-Go/Config"
	"Album-Go/Routes"
	"fmt"
)

func main() {

	Config.ConnectDatabase()

	r := Routes.SetupRouter()

	fmt.Println("-------------------------------------------")
	fmt.Println("Server is running on http://localhost:8080")
	fmt.Println("API Endpoint: http://localhost:8080/api/Album")
	fmt.Println("-------------------------------------------")

	r.Run(":8080")
}
