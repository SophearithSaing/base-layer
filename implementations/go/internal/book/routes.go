package book

import (
	"baselayer/internal/auth"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, handler *handler, authMiddleware auth.AuthMiddleware) {
	mux.Handle("POST /books/create", authMiddleware(http.HandlerFunc(handler.createBook)))
	mux.Handle("POST /books/bulk/create", authMiddleware(http.HandlerFunc(handler.bulkCreateBooks)))
	mux.Handle("GET /books", authMiddleware(http.HandlerFunc(handler.listBooks)))
	mux.Handle("GET /books/{id}", authMiddleware(http.HandlerFunc(handler.getBookByID)))
	mux.Handle("PATCH /books/{id}", authMiddleware(http.HandlerFunc(handler.updateBook)))
}
