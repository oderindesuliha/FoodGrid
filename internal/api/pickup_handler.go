package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
)

type PickupHandler struct {
	pickupService service.PickupService
}

func NewPickupHandler(pickupService service.PickupService) *PickupHandler {
	return &PickupHandler{
		pickupService: pickupService,
	}
}

type SchedulePickupRequest struct {
	ID          string `json:"id"`
	FoodItemID  string `json:"food_item_id"`
	ScheduledAt string `json:"scheduled_at"`
}

type PickupResponse struct {
	ID          string    `json:"id"`
	FoodItemID  string    `json:"food_item_id"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

func (h *PickupHandler) SchedulePickup(w http.ResponseWriter, r *http.Request) {
	var req SchedulePickupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid scheduled_at format")
		return
	}

	pickup, err := h.pickupService.SchedulePickup(r.Context(), req.ID, req.FoodItemID, scheduledAt)
	if err != nil {
		if errors.Is(err, service.ErrPickupAlreadyExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidPickupTime) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := PickupResponse{
		ID:          pickup.ID,
		FoodItemID:  pickup.FoodItemID,
		ScheduledAt: pickup.ScheduledAt,
	}

	respondJSON(w, http.StatusCreated, response)
}

func (h *PickupHandler) GetPickup(w http.ResponseWriter, r *http.Request, pickupID string) {
	pickup, err := h.pickupService.GetPickup(r.Context(), pickupID)
	if err != nil {
		if errors.Is(err, repository.ErrPickupNotFound) {
			respondError(w, http.StatusNotFound, "Pickup not found")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := PickupResponse{
		ID:          pickup.ID,
		FoodItemID:  pickup.FoodItemID,
		ScheduledAt: pickup.ScheduledAt,
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *PickupHandler) ListPickups(w http.ResponseWriter, r *http.Request) {
	foodItemID := r.URL.Query().Get("food_item_id")

	if foodItemID == "" {
		respondError(w, http.StatusBadRequest, "food_item_id query parameter is required")
		return
	}

	pickups, err := h.pickupService.ListPickupsByFoodItem(r.Context(), foodItemID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]PickupResponse, len(pickups))
	for i, pickup := range pickups {
		response[i] = PickupResponse{
			ID:          pickup.ID,
			FoodItemID:  pickup.FoodItemID,
			ScheduledAt: pickup.ScheduledAt,
		}
	}

	respondJSON(w, http.StatusOK, response)
}
