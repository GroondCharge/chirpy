package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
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
	w.WriteHeader(code)
	w.Write(response)
	return nil
}
func respondWithError(w http.ResponseWriter, code int, msg string) error {
	return respondWithJSON(w, code, map[string]string{"error": msg})
}
func handlerForJSON(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type requestBody struct {
		Body string `json:"body"`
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
	respondWithJSON(w, 200, map[string]bool{"valid": true})

}

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (c *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fileserverHits.Add(1)
		w.Header().Add("Content-Type", "text/html")
		next.ServeHTTP(w, r)
	})
}

func main() {
	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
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
