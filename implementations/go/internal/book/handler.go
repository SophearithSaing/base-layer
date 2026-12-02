package book

import (
	"baselayer/internal/api"
	"encoding/json"
	"net/http"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{service: service}
}

func (h *handler) createBook(w http.ResponseWriter, r *http.Request) {
	var payload createBookPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	id, err := h.service.createBook(r.Context(), payload)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	api.JSONResponseWriter(w, http.StatusCreated, api.GenericCreatedResponse{
		ID:      id,
		Message: "book created",
	})
}

func (h *handler) listBooks(w http.ResponseWriter, r *http.Request) {
	books, err := h.service.listBooks(r.Context())
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	api.JSONResponseWriter(w, http.StatusOK, books)
}

func (h *handler) bulkCreateBooks(w http.ResponseWriter, r *http.Request) {
	var payloads []createBookPayload
	err := json.NewDecoder(r.Body).Decode(&payloads)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusBadRequest, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	ids, err := h.service.bulkCreateBooks(r.Context(), payloads)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	api.JSONResponseWriter(w, http.StatusCreated, api.GenericBulkCreatedResponse{
		IDs:     ids,
		Message: "books created",
	})
}

func (h *handler) getBookByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	book, err := h.service.getBookByID(r.Context(), id)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	api.JSONResponseWriter(w, http.StatusOK, book)
}

func (h *handler) updateBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var payload updateBookPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	book, err := h.service.updateBook(r.Context(), id, payload)
	if err != nil {
		api.JSONResponseWriter(w, http.StatusInternalServerError, api.GenericResponse{
			Message: err.Error(),
		})
		return
	}
	api.JSONResponseWriter(w, http.StatusOK, book)
}
