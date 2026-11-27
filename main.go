package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Les données envoyées aux gabarits (champs en majuscule, comme dans le cours).
type PageData struct {
	Titre   string
	Code    int
	Message string
}

var pages = map[string]*template.Template{}

// Chaque page = le gabarit de base + son propre fichier.
func chargerPages() {
	for _, nom := range []string{"accueil", "erreur"} {
		pages[nom] = template.Must(template.ParseFiles(
			"templates/base.html",
			"templates/"+nom+".html",
		))
	}
}

func afficher(w http.ResponseWriter, nom string, statut int, data PageData) {
	var buf bytes.Buffer
	if err := pages[nom].ExecuteTemplate(&buf, "base", data); err != nil {
		log.Println("erreur de gabarit :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	buf.WriteTo(w)
}

// Page d'erreur réutilisable : 400, 404, 502...
func pageErreur(w http.ResponseWriter, statut int, message string) {
	afficher(w, "erreur", statut, PageData{
		Titre:   "Erreur " + strconv.Itoa(statut),
		Code:    statut,
		Message: message,
	})
}

func accueil(w http.ResponseWriter, r *http.Request) {
	afficher(w, "accueil", http.StatusOK, PageData{Titre: "Accueil"})
}

func introuvable(w http.ResponseWriter, r *http.Request) {
	pageErreur(w, http.StatusNotFound, "La page demandée n'existe pas.")
}

func main() {
	chargerPages()

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", accueil)
	mux.HandleFunc("/", introuvable) // toute autre adresse : 404

	srv := &http.Server{
		Addr:              "localhost:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Serveur démarré sur http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
