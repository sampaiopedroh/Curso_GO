package rotas

import (
	. "api/src/controllers"
	"net/http"
)

var rotasUsuarios = []Rota{
	{
		URI:                "/usuarios",
		Metodo:             http.MethodPost,
		Funcao:             CriarUsuario,
		RequerAutenticacao: false,
	},
	{
		URI:                "/usuarios",
		Metodo:             http.MethodGet,
		Funcao:             ListarUsuarios,
		RequerAutenticacao: false,
	},
	{
		URI:                "/usuarios/{userId}",
		Metodo:             http.MethodGet,
		Funcao:             BuscarUsuario,
		RequerAutenticacao: false,
	},
	{
		URI:                "/usuarios/{userId}",
		Metodo:             http.MethodPut,
		Funcao:             AlterarUsuario,
		RequerAutenticacao: false,
	},
	{
		URI:                "/usuarios/{userId}",
		Metodo:             http.MethodDelete,
		Funcao:             DeletarUsuario,
		RequerAutenticacao: false,
	},
}
