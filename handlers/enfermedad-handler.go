package handlers

import (
	"net/http"
	"encoding/json"
	"strconv"
)

type Enfermedad struct {
	Id int `json:"id"`
	Nombre string `json:"nombre"`
	Sintomas string `json:"sintomas"`
	Signos string `json:"signos"`
	Medicamento string `json:"medicamento"`
}

var enfermedades = []Enfermedad{
	{1, "Gripe", "dolor de garganta, dolor muscular", "fiebre, congestion nasal", "Paracetamol"},
	{2, "Diabetes tipo 2", "mucha sed, cansancio", "glucosa en ayunas elevada", "Metformina"},
	{3, "Hipertension arterial", "dolor de cabeza, mareo", "presion arterial mayor a 140/90", "Losartan"},
}
var SigIDenf = 4

// -------------------------------------------------------------------------------------------------------

func GETenfermedades(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader((http.StatusOK))
	err := json.NewEncoder(w).Encode(enfermedades)

	if err != nil {
		http.Error(w, "Error al codificar el JSON", http.StatusInternalServerError)
	}
}

func GETenfermedadByID(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id")) // r.PathValue("id") toma el {id} de la ruta como texto y Atoi lo convierte a numero
	if err != nil {
		http.Error(w, "ID invalido", http.StatusBadRequest)
		return
	}

	for _, enf := range enfermedades {
		if enf.Id == id {
			json.NewEncoder(w).Encode(enf)
			return
		}
	}
	http.Error(w, "Enfermedad no encontrada", http.StatusNotFound)
}

func CREATEenfermedad(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	var nueva Enfermedad
	err := json.NewDecoder(r.Body).Decode(&nueva)
	if err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	nueva.Id = SigIDenf 
	SigIDenf++
	enfermedades = append(enfermedades,nueva)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nueva)
}

func UPDATEenfermedad(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id")) 
	if err != nil {
		http.Error(w, "ID invalido", http.StatusBadRequest)
		return
	}

	var datos Enfermedad
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	for i := range enfermedades {
		if enfermedades[i].Id == id {
			enfermedades[i].Nombre = datos.Nombre
			enfermedades[i].Sintomas = datos.Sintomas
			enfermedades[i].Signos = datos.Signos
			enfermedades[i].Medicamento = datos.Medicamento
			json.NewEncoder(w).Encode(enfermedades[i])
			return
		}
	}
	http.Error(w, "Enfermedad no encontrada", http.StatusNotFound)
}

func DELETEenfermedad(w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, e := range enfermedades {
		if e.Id == id {
			enfermedades = append(enfermedades[:i], enfermedades[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Enfermedad no encontrada", http.StatusNotFound)
}
