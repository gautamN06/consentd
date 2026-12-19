package api 

import "net/http"


// CORS lets browser app at allowedOrigin call this api

func CORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-ALlow-Methods", "GET, POST, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// before a post or put with JSON body browser will send 
		// an OPTIONS preflight request to ask for permission

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return 
		}
		next.ServeHTTP(w, r)
	})
}
