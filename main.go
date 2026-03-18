package main

import "net/http"

func main() {
	myMux := http.NewServeMux()
	myServer := http.Server{
		Handler: myMux,
		Addr:    ":8080",
	}
	myServer.ListenAndServe()

}
