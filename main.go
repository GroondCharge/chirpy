package main

import (
	"chirpy/internal/database"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func healthz(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8") // normal header
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}
func (apiCfg *apiConfig) metrics(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	//val := string(apiCfg.fileserverHits.Load())
	//emptyOne := []byte{}
	w.Write([]byte(fmt.Append([]byte(fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, apiCfg.fileserverHits.Load())))))
}
func validate_chirt(w http.ResponseWriter, r *http.Request) {

}
func (apiCfg *apiConfig) middlewareReset(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	apiCfg.fileserverHits.Store(0)
	w.Write([]byte(fmt.Append([]byte("Hits: "), apiCfg.fileserverHits.Load())))
}

// writing reponses for JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) error {
	response, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
	return nil
}
func respondWithError(w http.ResponseWriter, code int, msg string) error {
	return respondWithJSON(w, code, map[string]string{"error": msg})
}
func handlerForJSON(w http.ResponseWriter, r *http.Request) {
	illegals := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":    true,
	}
	defer r.Body.Close()
	type requestBody struct {
		Body string `json:"body"`
	}
	type cleanedRequestBody struct {
		CleanedBody string `json:"cleaned_body"`
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
		return
	}
	params := requestBody{}
	err = json.Unmarshal(data, &params)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
		return
	}
	toolong := map[string]string{"error": "Chirp is too long"}
	if len(params.Body) > 400 {
		respondWithError(w, 400, toolong["error"])
		return
	}
	splitBod := strings.Split(params.Body, " ")
	for i, word := range splitBod {
		_, ok := illegals[strings.ToLower(word)]
		if ok {
			splitBod[i] = "****"
		}
	}
	cleanedParams := cleanedRequestBody{}
	joined := strings.Join(splitBod, " ")
	cleanedParams.CleanedBody = joined
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
	}
	respondWithJSON(w, 200, cleanedParams)

}

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
}

func (c *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fileserverHits.Add(1)
		w.Header().Add("Content-Type", "text/html")
		next.ServeHTTP(w, r)
	})
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return
	}
	dbQueries := database.New(db)
	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries:      dbQueries,
	}
	myMux := http.NewServeMux()
	myServer := http.Server{
		Handler: myMux,
		Addr:    ":8080",
	}
	myMux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	myMux.HandleFunc("POST /admin/reset", apiCfg.middlewareReset)
	myMux.HandleFunc("GET /api/healthz", healthz)
	myMux.HandleFunc("GET /admin/metrics", apiCfg.metrics)
	myMux.HandleFunc("POST /api/validate_chirp", handlerForJSON)
	myServer.ListenAndServe()

}
