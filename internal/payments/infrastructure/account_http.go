package infrastructure

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type AccountService struct {
	repo *AccountRepositoryPostgres
}

func NewAccountService(repo *AccountRepositoryPostgres) *AccountService {
	return &AccountService{repo: repo}
}

type createAccountRequest struct {
	UserID string `json:"userid"`
}

type topUpRequest struct {
	UserID string `json:"userid"`
	Amount int64  `json:"amount"`
}

type balanceResponse struct {
	UserID  string `json:"userid"`
	Balance int64  `json:"balance"`
}

func (s *AccountService) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/accounts", s.handleCreateAccount)
	r.Post("/accounts/topup", s.handleTopUp)
	r.Get("/accounts/balance", s.handleGetBalance)
	return r
}

// Create Account
// @Summary Create account
// @Description Создать счет пользователя
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body createAccountRequest true "Account data"
// @Success 201
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /accounts [post]
func (s *AccountService) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := s.repo.CreateAccount(r.Context(), req.UserID); err != nil {
		http.Error(w, "failed to create account", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// Top Up
// @Summary Top up account
// @Description Пополнить баланс пользователя
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body topUpRequest true "Top up data"
// @Success 200
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /accounts/topup [post]
func (s *AccountService) handleTopUp(w http.ResponseWriter, r *http.Request) {
	var req topUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		http.Error(w, "amount must be > 0", http.StatusBadRequest)
		return
	}

	if err := s.repo.TopUp(r.Context(), req.UserID, req.Amount); err != nil {
		http.Error(w, "failed to topup", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Get Balance
// @Summary Get balance
// @Description Получить баланс по userid
// @Tags accounts
// @Accept json
// @Produce json
// @Param userid query string true "User ID"
// @Success 200 {object} balanceResponse
// @Failure 400 {string} string
// @Failure 404 {string} string
// @Router /accounts/balance [get]
func (s *AccountService) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("userid")
	if userID == "" {
		http.Error(w, "missing userid", http.StatusBadRequest)
		return
	}

	balance, err := s.repo.GetBalance(r.Context(), userID)
	if err != nil {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(balanceResponse{UserID: userID, Balance: balance})
}
