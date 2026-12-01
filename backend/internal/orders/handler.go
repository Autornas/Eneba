package orders

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Autornas/Eneba/backend/internal/auth"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mounts the checkout and order routes; all of them require a signed-in user.
func (h *Handler) Register(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Post("/checkout", h.checkout)
		r.Get("/orders", h.list)
		r.Get("/orders/{id}", h.get)
	})
}

type shortageBody struct {
	Error     string     `json:"error"`
	Shortages []Shortage `json:"shortages"`
}

type orderBody struct {
	Error string `json:"error,omitempty"`
	Order Order  `json:"order"`
}

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	var req CheckoutRequest
	if err := httpx.ReadJSON(w, r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := h.svc.Checkout(r.Context(), user.ID, r.Header.Get("Idempotency-Key"), req)
	var short *ShortageError
	if errors.As(err, &short) {
		httpx.WriteJSON(w, http.StatusConflict, shortageBody{Error: short.Error(), Shortages: short.Shortages})
		return
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if res.Replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	// The status is derived from the order's state, so a replay gets exactly the same answer.
	status, body := checkoutResponse(res.Order)
	httpx.WriteJSON(w, status, body)
}

func checkoutResponse(o Order) (int, orderBody) {
	switch o.Status {
	case StatusFulfilled:
		return http.StatusCreated, orderBody{Order: o}
	case StatusFailed:
		return http.StatusPaymentRequired, orderBody{Error: "payment declined", Order: o}
	case StatusExpired:
		return http.StatusConflict, orderBody{Error: "this checkout expired; start a new one", Order: o}
	default: // pending/paid: a parallel request with the same key is still running
		return http.StatusAccepted, orderBody{Order: o}
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	list, err := h.svc.Orders(r.Context(), user.ID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, struct {
		Orders []OrderSummary `json:"orders"`
	}{list})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, httpx.NotFound("order not found"))
		return
	}
	o, err := h.svc.Order(r.Context(), user.ID, id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}
