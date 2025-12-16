package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"FoodGrid/internal/service"
)

type Router struct {
	mux           *http.ServeMux
	authHandler   *AuthHandler
	donorHandler  *DonorHandler
	foodHandler   *FoodItemHandler
	pickupHandler *PickupHandler
}

func NewRouter(authService service.AuthService, donorService service.DonorService, foodService service.FoodItemService, pickupService service.PickupService) http.Handler {
	r := &Router{
		mux: http.NewServeMux(),
	}

	if authService != nil {
		r.authHandler = NewAuthHandler(authService)
	}
	if donorService != nil {
		r.donorHandler = NewDonorHandler(donorService)
	}
	if foodService != nil {
		r.foodHandler = NewFoodItemHandler(foodService)
	}
	if pickupService != nil {
		r.pickupHandler = NewPickupHandler(pickupService)
	}

	r.registerRoutes()
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

func (r *Router) registerRoutes() {
	// Use a single handler for all routes
	r.mux.HandleFunc("/", r.routeAll)
}

func (r *Router) routeAll(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Health check
	if path == "/health" {
		r.healthCheck(w, req)
		return
	}

	// Auth routes
	if r.authHandler != nil && strings.HasPrefix(path, "/v1/auth") {
		r.routeAuth(w, req)
		return
	}

	// Donor routes
	if r.donorHandler != nil && strings.HasPrefix(path, "/v1/donors") {
		r.routeDonors(w, req)
		return
	}

	// Food item routes
	if r.foodHandler != nil && strings.HasPrefix(path, "/v1/food-items") {
		r.routeFoodItems(w, req)
		return
	}

	// Pickup routes
	if r.pickupHandler != nil && strings.HasPrefix(path, "/v1/pickups") {
		r.routePickups(w, req)
		return
	}

	http.NotFound(w, req)
}

func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "FoodGrid API",
	})
}

// Donor handlers
func (r *Router) routeDonors(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Handle collection endpoints: /v1/donors or /v1/donors/
	if path == "/v1/donors" || path == "/v1/donors/" {
		r.handleDonors(w, req)
		return
	}

	// Extract ID from path like /v1/donors/donor-1
	id := strings.TrimPrefix(path, "/v1/donors/")
	r.handleDonorByID(w, req, id)
}

func (r *Router) handleDonors(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.donorHandler.RegisterDonor(w, req)
	case http.MethodGet:
		r.donorHandler.ListDonors(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handleDonorByID(w http.ResponseWriter, req *http.Request, id string) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.donorHandler.GetDonor(w, req, id)
}

// Food item handlers
func (r *Router) routeFoodItems(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Handle collection endpoints: /v1/food-items or /v1/food-items/
	if path == "/v1/food-items" || path == "/v1/food-items/" {
		r.handleFoodItems(w, req)
		return
	}

	// Extract ID from path like /v1/food-items/item-1
	id := strings.TrimPrefix(path, "/v1/food-items/")
	r.handleFoodItemByID(w, req, id)
}

func (r *Router) handleFoodItems(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.foodHandler.AddFoodItem(w, req)
	case http.MethodGet:
		r.foodHandler.ListFoodItems(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handleFoodItemByID(w http.ResponseWriter, req *http.Request, id string) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.foodHandler.GetFoodItem(w, req, id)
}

// Pickup handlers
func (r *Router) routePickups(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Handle collection endpoints: /v1/pickups or /v1/pickups/
	if path == "/v1/pickups" || path == "/v1/pickups/" {
		r.handlePickups(w, req)
		return
	}

	// Extract ID from path like /v1/pickups/pickup-1
	id := strings.TrimPrefix(path, "/v1/pickups/")
	r.handlePickupByID(w, req, id)
}

func (r *Router) handlePickups(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.pickupHandler.SchedulePickup(w, req)
	case http.MethodGet:
		r.pickupHandler.ListPickups(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handlePickupByID(w http.ResponseWriter, req *http.Request, id string) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.pickupHandler.GetPickup(w, req, id)
}

// Auth handlers
func (r *Router) routeAuth(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	switch path {
	case "/v1/auth/register":
		if req.Method == http.MethodPost {
			r.authHandler.Register(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/login":
		if req.Method == http.MethodPost {
			r.authHandler.Login(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/verify":
		if req.Method == http.MethodGet {
			r.authHandler.VerifyEmail(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/refresh":
		if req.Method == http.MethodPost {
			r.authHandler.RefreshToken(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/validate":
		if req.Method == http.MethodPost {
			r.authHandler.ValidateToken(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/forgot-password":
		if req.Method == http.MethodPost {
			r.authHandler.RequestPasswordReset(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	case "/v1/auth/reset-password":
		if req.Method == http.MethodPost {
			r.authHandler.ResetPassword(w, req)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	default:
		http.NotFound(w, req)
	}
}
