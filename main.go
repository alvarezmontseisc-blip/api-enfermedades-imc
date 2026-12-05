package main

import (
	"fmt"
	"net/http"

	"github.com/alvarezmontseisc-blip/api-enfermedades-imc/handlers"
)

func health(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"server":"ok"}`))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	
	mux.HandleFunc("GET /enfermedades", handlers.GETenfermedades)
	mux.HandleFunc("GET /enfermedades/{id}", handlers.GETenfermedadByID)
	mux.HandleFunc("POST /enfermedades", handlers.CREATEenfermedad)
	mux.HandleFunc("PUT /enfermedades/{id}", handlers.UPDATEenfermedad)
	mux.HandleFunc("DELETE /enfermedades/{id}", handlers.DELETEenfermedad)

	mux.HandleFunc("GET /imc", handlers.GETpersonas)
	mux.HandleFunc("GET /imc/{id}", handlers.GETpersonaByID)
	mux.HandleFunc("POST /imc", handlers.CREATEpersona)
	mux.HandleFunc("PUT /imc/{id}", handlers.UPDATEpersona)
	mux.HandleFunc("DELETE /imc/{id}", handlers.DELETEpersona) 

	fmt.Println("Servidor HTTP en localhost:8081")
	
	err := http.ListenAndServe(":8081", mux)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
}
}