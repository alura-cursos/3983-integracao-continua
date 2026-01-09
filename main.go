package main

import (
	"github.com/guilhermeonrails/api-go-gin/database"
	"github.com/guilhermeonrails/api-go-gin/routes"
)

func main() {
	// Conecta ao banco de dados
	database.ConectaComBancoDeDados()

	// Inicia o servidor escutando em todas as interfaces
	routes.HandleRequest("0.0.0.0:8080")
}
