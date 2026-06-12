package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/rafgod/mutants-go/internal/dto"
	"github.com/rafgod/mutants-go/internal/service"
	"github.com/rafgod/mutants-go/internal/validator"
)

type MutantsHandler struct {
	mutantsService *service.MutantsService
	validator      *validator.RequestValidator
}

func NewMutantsHandler(mutantsService *service.MutantsService, v *validator.RequestValidator) *MutantsHandler {
	return &MutantsHandler{
		mutantsService: mutantsService,
		validator:      v,
	}
}

func (h *MutantsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var request dto.MutantRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("invalid request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if !h.validator.ValidateMutantRequest(request) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if h.mutantsService.IsMutant(request.DNA) {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusForbidden)
}
