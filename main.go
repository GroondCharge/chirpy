package main

import "net/http"

func main() {
	myMux := http.NewServeMux()
	myServer := http.Server{
		Handler: myMux,
		Addr:    ":8080",
	}
	myMux.Handle("/", http.FileServer(http.Dir(".")))
	myServer.ListenAndServe()

}
