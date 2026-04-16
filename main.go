package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type User struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	Password    string    `json:"password"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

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
func (c *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
	}
	user := User{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
	}
	hash, err := auth.HashPassword(user.Password)
	dbUser, err := c.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          user.Email,
		HashedPassword: hash,
	})
	user.CreatedAt = dbUser.CreatedAt
	user.UpdatedAt = dbUser.UpdatedAt
	user.Email = dbUser.Email
	user.ID = dbUser.ID
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
	}
	respondWithJSON(w, 201, user)

}

type chirp struct {
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
}

func (c *apiConfig) handlerForJSON(w http.ResponseWriter, r *http.Request) {
	illegals := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":    true,
	}
	defer r.Body.Close()
	type requestBody struct {
		Body string `json:"body"`
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
		return
	}
	headers := http.Header.Clone(r.Header)
	bearerToken, err := auth.GetBearerToken(headers)
	if err != nil {
		respondWithError(w, 503, "couldnt clone headers")
		return
	}
	isValid, err := auth.ValidateJWT(bearerToken, c.jwtSecret)
	// if err != nil {
	// 	//fmt.Printf("TOKEN: %v\n", bearerToken)
	// 	//fmt.Printf("is valid: %v\n", isValid)
	// 	respondWithError(w, 503, "could not validate jwt")
	// 	return
	// }
	if err != nil {
		respondWithError(w, 401, "Unauthorized")
		return
	}
	//fmt.Printf("USER Is VALIDATED: %v", myUser)
	params := requestBody{}
	err = json.Unmarshal(data, &params)
	if err != nil {
		respondWithError(w, 503, "Something went wrong")
		return
	}
	if len(params.Body) > 400 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	splitBod := strings.Split(params.Body, " ")
	for i, word := range splitBod {
		_, ok := illegals[strings.ToLower(word)]
		if ok {
			splitBod[i] = "****"
		}
	}
	joined := strings.Join(splitBod, " ")
	params.Body = joined
	// filtered for length done
	author, err := c.dbQueries.GetUserFromID(r.Context(), isValid)
	if err != nil {
		respondWithError(w, 403, "Unauthorized (no user)")
	}

	chirper, err := c.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      params.Body,
		UserID:    author.ID,
	})
	createdChirp := chirp{
		Body:      chirper.Body,
		CreatedAt: chirper.CreatedAt,
		UpdatedAt: chirper.UpdatedAt,
		ID:        chirper.ID,
		UserID:    chirper.UserID,
	}
	if err != nil {
		respondWithError(w, 503, "something went wrong creating the chirp")
	}
	respondWithJSON(w, 201, createdChirp)
}
func (c *apiConfig) getAllChirps(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	gatheredChirps := []chirp{}
	optionalAuthor := r.URL.Query().Get("author_id")
	optionalSorting := r.URL.Query().Get("sort")
	var chirpData []database.Chirp
	var err error
	if optionalAuthor != "" {
		userID, err := uuid.Parse(optionalAuthor)
		chirpData, err = c.dbQueries.GetChirpsOfUser(r.Context(), userID)
		if err != nil {
			respondWithError(w, 503, "error getting chirps")
			return
		}
	} else {
		chirpData, err = c.dbQueries.GetAllChirps(r.Context())
		if err != nil {
			respondWithError(w, 503, "error getting chirps")
			return
		}
	}
	for _, eachChirp := range chirpData {
		gatheredChirps = append(gatheredChirps, chirp{
			ID:        eachChirp.ID,
			CreatedAt: eachChirp.CreatedAt,
			UpdatedAt: eachChirp.UpdatedAt,
			Body:      eachChirp.Body,
			UserID:    eachChirp.UserID,
		})
	}

	if optionalSorting != "" {
		if optionalSorting == "asc" {
			sort.Slice(gatheredChirps, func(i, j int) bool { return gatheredChirps[i].CreatedAt.Before(gatheredChirps[j].CreatedAt) })
		} else if optionalSorting == "desc" {
			sort.Slice(gatheredChirps, func(i, j int) bool { return gatheredChirps[i].CreatedAt.After(gatheredChirps[j].CreatedAt) })
		}
	}
	respondWithJSON(w, 200, gatheredChirps)
}
func (c *apiConfig) getSingleChirp(w http.ResponseWriter, r *http.Request) {
	path := r.PathValue("chirpID")
	if path == "" {
		respondWithError(w, 503, "No id provided")
		return
	}
	chosenUUID, err := uuid.Parse(path)
	//fmt.Printf("chosen one %v\npath %v\n", chosenUUID, path)
	if err != nil {
		respondWithError(w, 503, "Cant parse into uuid")
		return
	}
	selectedChirp, err := c.dbQueries.GetChirp(r.Context(), chosenUUID)
	if err != nil {
		respondWithError(w, 404, "Not found")
		return
	}
	returningChirp := chirp{
		ID:        selectedChirp.ID,
		CreatedAt: selectedChirp.CreatedAt,
		UpdatedAt: selectedChirp.UpdatedAt,
		Body:      selectedChirp.Body,
		UserID:    selectedChirp.UserID,
	}
	respondWithJSON(w, 200, returningChirp)
}

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
	jwtSecret      string
	polkaKey       string
}

func (c *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fileserverHits.Add(1)
		w.Header().Add("Content-Type", "text/html")
		next.ServeHTTP(w, r)
	})
}
func (c *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	godotenv.Load()
	platform := os.Getenv("PLATFORM")
	if platform != "DEV" {
		respondWithError(w, 403, "Forbidden")
	}
	err := c.dbQueries.DeleteAllUsers(r.Context())
	if err != nil {
		respondWithJSON(w, 503, "Something went wrong")
	}
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	secret := os.Getenv("SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return
	}
	dbQueries := database.New(db)
	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries:      dbQueries,
		jwtSecret:      secret,
		polkaKey:       polkaKey,
	}
	myMux := http.NewServeMux()
	myServer := http.Server{
		Handler: myMux,
		Addr:    ":8080",
	}
	myMux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	//myMux.HandleFunc("POST /admin/reset", apiCfg.middlewareReset)
	myMux.HandleFunc("GET /api/healthz", healthz)
	myMux.HandleFunc("GET /admin/metrics", apiCfg.metrics)
	myMux.HandleFunc("POST /api/chirps", apiCfg.handlerForJSON)
	myMux.HandleFunc("POST /api/users", apiCfg.handlerUsers)
	myMux.HandleFunc("POST /admin/reset", apiCfg.resetHandler)
	myMux.HandleFunc("GET /api/chirps", apiCfg.getAllChirps)
	myMux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getSingleChirp)
	myMux.HandleFunc("POST /api/login", apiCfg.loginHandler)
	myMux.HandleFunc("POST /api/refresh", apiCfg.refreshHandler)
	myMux.HandleFunc("POST /api/revoke", apiCfg.revokeHandler)
	myMux.HandleFunc("PUT /api/users", apiCfg.updateUser)
	myMux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.deleteChirp)
	myMux.HandleFunc("POST /api/polka/webhooks", apiCfg.webhookHandler)
	myServer.ListenAndServe()

}
