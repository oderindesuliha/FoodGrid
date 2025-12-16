package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
)

type DonorHandler struct {
	donorService service.DonorService
}

func NewDonorHandler(donorService service.DonorService) *DonorHandler {
	return &DonorHandler{
		donorService: donorService,
	}
}

type RegisterDonorRequest struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

type DonorResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

func (h *DonorHandler) RegisterDonor(w http.ResponseWriter, r *http.Request) {
	var req RegisterDonorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	donor, err := h.donorService.RegisterDonor(r.Context(), req.ID, req.Name, req.Location)
	if err != nil {
		if errors.Is(err, service.ErrDonorAlreadyExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := DonorResponse{
		ID:       donor.ID,
		Name:     donor.Name,
		Location: donor.Location,
	}

	respondJSON(w, http.StatusCreated, response)
}

func (h *DonorHandler) GetDonor(w http.ResponseWriter, r *http.Request, donorID string) {
	donor, err := h.donorService.GetDonor(r.Context(), donorID)
	if err != nil {
		if errors.Is(err, repository.ErrDonorNotFound) {
			respondError(w, http.StatusNotFound, "Donor not found")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := DonorResponse{
		ID:       donor.ID,
		Name:     donor.Name,
		Location: donor.Location,
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *DonorHandler) ListDonors(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 10
	}

	donors, err := h.donorService.ListDonors(r.Context(), limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]DonorResponse, len(donors))
	for i, donor := range donors {
		response[i] = DonorResponse{
			ID:       donor.ID,
			Name:     donor.Name,
			Location: donor.Location,
		}
	}

	respondJSON(w, http.StatusOK, response)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
