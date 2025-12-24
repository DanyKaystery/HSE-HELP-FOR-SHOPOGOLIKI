package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/domain"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

type OrderService struct {
	repo *OrderRepositoryPostgres
}

func NewOrderService(repo *OrderRepositoryPostgres) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

type createOrderRequest struct {
	UserID      string `json:"userid"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

type orderResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userid"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *OrderService) Routes() http.Handler {
	r := chi.NewRouter()

	r.Post("/orders", s.handleCreateOrder)
	r.Get("/orders/{id}", s.handleGetOrderByID)
	r.Get("/orders", s.handleListOrdersByUserID)

	return r
}

// Create Order
// @Summary      Create order
// @Description  Создать новый заказ
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        request  body      createOrderRequest  true  "Order data"
// @Success      201      {object}  orderResponse
// @Failure      400      {string}  string
// @Failure      500      {string}  string
// @Router       /orders [post]
func (s *OrderService) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// userid comes from query (main contract) with fallback to body.
	uid := r.URL.Query().Get("userid")
	if uid == "" {
		uid = req.UserID
	}
	if uid == "" {
		http.Error(w, "missing userid", http.StatusBadRequest)
		return
	}

	userID := models.NewUserID(uid)

	amount, err := domain.NewMoneyAmount(req.Amount)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}

	desc, err := domain.NewOrderDescription(req.Description)
	if err != nil {
		http.Error(w, "invalid description", http.StatusBadRequest)
		return
	}

	order, err := domain.NewOrder(userID, amount, desc)
	if err != nil {
		http.Error(w, "cannot create order", http.StatusBadRequest)
		return
	}

	if err := s.repo.Save(r.Context(), order); err != nil {
		http.Error(w, "failed to save order", http.StatusInternalServerError)
		return
	}

	resp := toOrderResponse(order)
	writeJSON(w, http.StatusCreated, resp)
}

// Get Order by ID
// @Summary      Get order
// @Description  Получить заказ по id
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  orderResponse
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Router       /orders/{id} [get]
func (s *OrderService) handleGetOrderByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	order, err := s.repo.FindByID(r.Context(), models.NewOrderID(id))
	if err != nil {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}

	resp := toOrderResponse(order)
	writeJSON(w, http.StatusOK, resp)
}

// List Orders by User
// @Summary      List orders
// @Description  Список заказов по userid
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        userid  query     string  true  "User ID"
// @Success      200     {array}   orderResponse
// @Failure      400     {string}  string
// @Failure      500     {string}  string
// @Router       /orders [get]
func (s *OrderService) handleListOrdersByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("userid")
	if userID == "" {
		http.Error(w, "missing userid", http.StatusBadRequest)
		return
	}

	orders, err := s.repo.FindByUserID(r.Context(), models.NewUserID(userID))
	if err != nil {
		http.Error(w, "failed to load orders", http.StatusInternalServerError)
		return
	}

	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, toOrderResponse(o))
	}

	writeJSON(w, http.StatusOK, resp)
}

func toOrderResponse(o *domain.Order) orderResponse {
	return orderResponse{
		ID:          o.ID().String(),
		UserID:      o.UserID().String(),
		Amount:      o.Amount().Int64(),
		Description: o.Description().String(),
		Status:      o.Status().String(),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func StartHTTPServer(ctx context.Context, addr string, service *OrderService) error {
	r := chi.NewRouter()
	r.Mount("/", service.Routes())

	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	return server.ListenAndServe()
}
