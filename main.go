package main

import (
	"Album-Go/Controllers"
	"Album-Go/Infrastructure"
	"Album-Go/Infrastructure/Repositories"
	"Album-Go/Usecases"
	"fmt"
)

func main() {
	Infrastructure.ConnectDatabase()

	albumRepo := Repositories.NewAlbumRepository(Infrastructure.DB)
	albumUsecase := Usecases.NewAlbumUsecase(albumRepo)
	albumCtrl := Controllers.NewAlbumController(albumUsecase)

	r := Infrastructure.SetupRouter(albumCtrl)

	fmt.Println("-------------------------------------------")
	fmt.Println("Server is running on http://localhost:8080")
	fmt.Println("API Endpoint: http://localhost:8080/api/Album")
	fmt.Println("-------------------------------------------")

	r.Run(":8080")
}
