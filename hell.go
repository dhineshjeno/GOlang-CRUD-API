package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	ISBN     string    `json:"ISBN"`
	Title    string    `json:"Title"`
	Director *Director `json:"Director"`
}
type Director struct {
	FirstName string `json:"Firstname"`
	LastName  string `json:"Lastname"`
}

var movies []Movie

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}
func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, j := range movies {
		if j.ID == params["id"] {
			json.NewEncoder(w).Encode(j)
			return
		}
	}
}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	movie.ID = strconv.Itoa(rand.Intn(10000000000))
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movies)
}

func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for i, j := range movies {
		if j.ID == params["id"] {
			movies = append(movies[:i], movies[i+1:]...)
			var movie Movie
			movie.ID = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(w).Encode(movie)
		}
	}
}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	parameter := mux.Vars(r)
	for i, j := range movies {
		if j.ID == parameter["id"] {
			movies = append(movies[:i], movies[i+1:]...)
			break
		}
	}

}
func main() {
	r := mux.NewRouter()

	movies = append(movies, Movie{ID: "1", ISBN: "1234", Title: "Avenger Infinity War", Director: &Director{FirstName: "Russo", LastName: "Brothers"}})
	movies = append(movies, Movie{ID: "2", ISBN: "1233", Title: "Avenger Endgame", Director: &Director{FirstName: "Russo", LastName: "Brothers"}})
	movies = append(movies, Movie{ID: "3", ISBN: "1235", Title: "Avenger Age of Ultron", Director: &Director{FirstName: "Russo", LastName: "Brothers"}})
	movies = append(movies, Movie{ID: "4", ISBN: "1236", Title: "The Avenger", Director: &Director{FirstName: "Russo", LastName: "Brothers"}})
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movie/{id}", getMovie).Methods("GET")
	r.HandleFunc("/create", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server port at 8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}

}
