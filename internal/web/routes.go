package web

import "net/http"

func Routes(handler *Handler) http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	mux.HandleFunc("/", handler.Home)

	return mux
}
