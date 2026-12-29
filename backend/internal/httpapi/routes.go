package httpapi

import "net/http"

func NewRouter(handler *ShirtHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /shirts", handler.ListShirts)
	mux.HandleFunc("POST /shirts", handler.CreateShirt)
	mux.HandleFunc("DELETE /shirts/{id}", handler.DeleteShirt)
	return mux
}
