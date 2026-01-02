package main

import (
	"api/src/config"
	. "api/src/router"
	"fmt"
	"log"
	"net/http"
)

func main() {
	config.Carregar()
	fmt.Printf("Rodando a API na porta: %d\n", config.Porta)

	r := Gerar()

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", config.Porta), r))
	
}
