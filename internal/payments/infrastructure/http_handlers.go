package infrastructure

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/domain"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

type PaymentService struct {
	repo *PaymentRepositoryPostgres
}

func NewPaymentService(repo *PaymentRepositoryPostgres) *PaymentService {
	return &PaymentService{
		repo: repo,
	}
}

type createPaymentRequest struct {
	OrderID     string `json:"orderid"`
	UserID      string `json:"userid"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

type paymentResponse struct {
	ID          string `json:"id"`
	OrderID     string `json:"orderid"`
	UserID      string `json:"userid"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *PaymentService) Routes() http.Handler {
	r := chi.NewRouter()

	r.Post("/payments", s.handleCreatePayment)
	r.Post("/payments/process", s.handleCreateAndProcessPayment)

	r.Get("/payments/{id}", s.handleGetPaymentByID)
	r.Get("/payments", s.handleListPaymentsByUserID)

	return r
}

// Create Payment
// @Summary Create payment
// @Description Создать платеж
// @Tags payments
// @Accept json
// @Produce json
// @Param request body createPaymentRequest true "Payment data"
// @Success 201 {object} paymentResponse
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /payments [post]
func (s *PaymentService) handleCreatePayment(w http.ResponseWriter, r *http.Request) {
	var req createPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	orderID := models.NewOrderID(req.OrderID)
	if orderID == "" {
		orderID = models.NewOrderID(uuid.NewString())
	}

	userID := models.NewUserID(req.UserID)

	amount, err := domain.NewMoneyAmount(req.Amount)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}

	desc, err := domain.NewPaymentDescription(req.Description)
	if err != nil {
		http.Error(w, "invalid description", http.StatusBadRequest)
		return
	}

	payment, err := domain.NewPayment(orderID, userID, amount, desc)
	if err != nil {
		http.Error(w, "cannot create payment", http.StatusBadRequest)
		return
	}

	if err := s.repo.Save(r.Context(), payment); err != nil {
		http.Error(w, "failed to save payment", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, toPaymentResponse(payment))
}

// Create and Process Payment
// @Summary Create and process payment
// @Description Создать платеж и сразу перевести в финальный статус
// @Tags payments
// @Accept json
// @Produce json
// @Param request body createPaymentRequest true "Payment data"
// @Success 201 {object} paymentResponse
// @Failure 400 {string} string
// @Failure 409 {string} string
// @Failure 500 {string} string
// @Router /payments/process [post]
func (s *PaymentService) handleCreateAndProcessPayment(w http.ResponseWriter, r *http.Request) {
	var req createPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	orderID := models.NewOrderID(req.OrderID)
	if orderID == "" {
		orderID = models.NewOrderID(uuid.NewString())
	}

	userID := models.NewUserID(req.UserID)

	amount, err := domain.NewMoneyAmount(req.Amount)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}

	desc, err := domain.NewPaymentDescription(req.Description)
	if err != nil {
		http.Error(w, "invalid description", http.StatusBadRequest)
		return
	}

	payment, err := domain.NewPayment(orderID, userID, amount, desc)
	if err != nil {
		http.Error(w, "cannot create payment", http.StatusBadRequest)
		return
	}

	if err := payment.StartProcessing(); err != nil {
		http.Error(w, "cannot start processing", http.StatusConflict)
		return
	}

	if err := payment.Finish(); err != nil {
		http.Error(w, "cannot finish", http.StatusConflict)
		return
	}

	if err := s.repo.Save(r.Context(), payment); err != nil {
		http.Error(w, "failed to save payment", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, toPaymentResponse(payment))
}

// Get Payment by ID
// @Summary Get payment
// @Description Получить платеж по id
// @Tags payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} paymentResponse
// @Failure 400 {string} string
// @Failure 404 {string} string
// @Router /payments/{id} [get]
func (s *PaymentService) handleGetPaymentByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	payment, err := s.repo.FindByID(r.Context(), models.NewPaymentID(id))
	if err != nil {
		http.Error(w, "payment not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, toPaymentResponse(payment))
}

// List Payments
// @Summary List payments
// @Description Список платежей по userid
// @Tags payments
// @Accept json
// @Produce json
// @Param userid query string true "User ID"
// @Success 200 {array} paymentResponse
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /payments [get]
func (s *PaymentService) handleListPaymentsByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("userid")
	if userID == "" {
		http.Error(w, "missing userid", http.StatusBadRequest)
		return
	}

	payments, err := s.repo.FindByUserID(r.Context(), models.NewUserID(userID))
	if err != nil {
		http.Error(w, "failed to load payments", http.StatusInternalServerError)
		return
	}

	resp := make([]paymentResponse, 0, len(payments))
	for _, p := range payments {
		resp = append(resp, toPaymentResponse(p))
	}

	writeJSON(w, http.StatusOK, resp)
}

func toPaymentResponse(p *domain.Payment) paymentResponse {
	return paymentResponse{
		ID:          p.ID().String(),
		OrderID:     p.OrderID().String(),
		UserID:      p.UserID().String(),
		Amount:      p.Amount().Int64(),
		Description: p.Description().String(),
		Status:      p.Status().String(),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
