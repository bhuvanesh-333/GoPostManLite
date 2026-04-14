package main

import (
	"fmt"
	"net/http"

	"gopostman/handler"
)

func main() {
	lmux := http.NewServeMux()
	lmux.HandleFunc("/api/request", handler.HandleRequest)

	lhandler := corsMiddleware(lmux)

	fmt.Println("Server listening on port 8080")
	lerr := http.ListenAndServe(":8080", lhandler)
	if lerr != nil {
		fmt.Println("Server failed:", lerr.Error())
	}
}

func corsMiddleware(pnext http.Handler) http.Handler {
	return http.HandlerFunc(func(pw http.ResponseWriter, pr *http.Request) {
		pw.Header().Set("Access-Control-Allow-Origin", "*")
		pw.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, PATCH")
		pw.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if pr.Method == "OPTIONS" {
			pw.WriteHeader(http.StatusOK)
			return
		}

		pnext.ServeHTTP(pw, pr)
	})
}
