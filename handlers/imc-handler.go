package handlers

import (
	"net/http"
	"encoding/json"
	"strconv"
)

type Persona struct {
	Id int `json:"id"`
	Nombre string `json:"nombre"`
	Peso float64 `json:"peso"`
	Estatura float64 `json:"estatura"`
	IMC float64 `json:"imc"`
	Clasificacion string `json:"clasificacion"`
}

var CalcIMC = []Persona{
	{1, "Montserrat", 50, 1.50, 1, ""},
	{2, "Metzli", 60, 1.70, 1, ""},
	{3, "Clara", 57, 1.68, 1, ""},
}
var SigIDimc= 4

func calcularIMC(Peso, Estatura float64) float64 {
	return Peso/(Estatura*Estatura)
}

func clasificar(IMC float64)string{
	if IMC < 18.5 {
		return "Bajo peso"
	} else if IMC < 25 {
		return "Normal"
	} else if IMC < 30 {
		return "Sobrepeso"
	}
	return "Obesidad"
}

func init() {
	for i := range CalcIMC {
		CalcIMC[i].IMC = calcularIMC(CalcIMC[i].Peso, CalcIMC[i].Estatura)
		CalcIMC[i].Clasificacion = clasificar(CalcIMC[i].IMC)
	}
}

// -------------------------------------------------------------------------------------------------------

func GETpersonas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(CalcIMC)

	if err != nil {
		http.Error(w, "Error al codificar el JSON", http.StatusInternalServerError)
	}
}

func GETpersonaByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for _, p := range CalcIMC {
		if p.Id == id {
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	http.Error(w, "Persona no encontrada", http.StatusNotFound)
}

func CREATEpersona(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var nueva Persona
	err := json.NewDecoder(r.Body).Decode(&nueva)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if nueva.Peso <= 0 || nueva.Estatura <= 0 {
		http.Error(w, "Peso y estatura deben ser mayores a 0", http.StatusBadRequest)
		return
	}

	nueva.Id = SigIDimc
	SigIDimc++
	nueva.IMC = calcularIMC(nueva.Peso, nueva.Estatura)
	nueva.Clasificacion = clasificar(nueva.IMC)
	CalcIMC = append(CalcIMC, nueva)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nueva)
}

func UPDATEpersona(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var datos Persona
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if datos.Peso <= 0 || datos.Estatura <= 0 {
		http.Error(w, "Peso y estatura deben ser mayores a 0", http.StatusBadRequest)
		return
	}

	for i := range CalcIMC {
		if CalcIMC[i].Id == id {
			CalcIMC[i].Nombre = datos.Nombre
			CalcIMC[i].Peso = datos.Peso
			CalcIMC[i].Estatura = datos.Estatura
			CalcIMC[i].IMC = calcularIMC(datos.Peso, datos.Estatura)
			CalcIMC[i].Clasificacion = clasificar(CalcIMC[i].IMC)
			json.NewEncoder(w).Encode(CalcIMC[i])
			return
		}
	}
	http.Error(w, "Persona no encontrada", http.StatusNotFound)
}

func DELETEpersona(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, p := range CalcIMC {
		if p.Id == id {
			CalcIMC = append(CalcIMC[:i], CalcIMC[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Persona no encontrada", http.StatusNotFound)
}