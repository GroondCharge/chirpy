package main

import (
	"fmt"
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
func (apiCfg *apiConfig) middlewareReset(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	apiCfg.fileserverHits.Store(0)
	w.Write([]byte(fmt.Append([]byte("Hits: "), apiCfg.fileserverHits.Load())))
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
	myServer.ListenAndServe()

}
