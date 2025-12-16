package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
)

type FoodItemHandler struct {
	foodService service.FoodItemService
}

func NewFoodItemHandler(foodService service.FoodItemService) *FoodItemHandler {
	return &FoodItemHandler{
		foodService: foodService,
	}
}

type AddFoodItemRequest struct {
	ID        string `json:"id"`
	DonorID   string `json:"donor_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	ExpiresAt string `json:"expires_at"`
}

type FoodItemResponse struct {
	ID        string    `json:"id"`
	DonorID   string    `json:"donor_id"`
	Name      string    `json:"name"`
	Quantity  int       `json:"quantity"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (h *FoodItemHandler) AddFoodItem(w http.ResponseWriter, r *http.Request) {
	var req AddFoodItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid expires_at format")
		return
	}

	item, err := h.foodService.AddFoodItem(r.Context(), req.ID, req.DonorID, req.Name, req.Quantity, expiresAt)
	if err != nil {
		if errors.Is(err, service.ErrFoodItemAlreadyExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := FoodItemResponse{
		ID:        item.ID,
		DonorID:   item.DonorID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		ExpiresAt: item.ExpiresAt,
	}

	respondJSON(w, http.StatusCreated, response)
}

func (h *FoodItemHandler) GetFoodItem(w http.ResponseWriter, r *http.Request, itemID string) {
	item, err := h.foodService.GetFoodItem(r.Context(), itemID)
	if err != nil {
		if errors.Is(err, repository.ErrFoodItemNotFound) {
			respondError(w, http.StatusNotFound, "Food item not found")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := FoodItemResponse{
		ID:        item.ID,
		DonorID:   item.DonorID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		ExpiresAt: item.ExpiresAt,
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *FoodItemHandler) ListFoodItems(w http.ResponseWriter, r *http.Request) {
	donorID := r.URL.Query().Get("donor_id")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 10
	}

	var items []*domain.FoodItemSimple
	var err error

	if donorID != "" {
		items, err = h.foodService.ListFoodByDonor(r.Context(), donorID)
	} else {
		items, err = h.foodService.ListAvailableFoodNearby(r.Context(), limit, offset)
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]FoodItemResponse, len(items))
	for i, item := range items {
		response[i] = FoodItemResponse{
			ID:        item.ID,
			DonorID:   item.DonorID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			ExpiresAt: item.ExpiresAt,
		}
	}

	respondJSON(w, http.StatusOK, response)
}
