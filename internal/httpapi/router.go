package httpapi

import (
	"log/slog"
	"net/http"

	"subscriptions-service/internal/service"

	"github.com/go-chi/chi/v5"
)

func NewRouter(logger *slog.Logger, svc *service.SubscriptionService) http.Handler {
	r := chi.NewRouter()

	r.Use(recoverMiddleware(logger))
	r.Use(loggingMiddleware(logger))

	handler := NewHandler(logger, svc)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Get("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "swagger/swagger.yaml")
	})

	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", handler.CreateSubscription)
		r.Get("/", handler.ListSubscriptions)
		r.Get("/total", handler.CalculateTotal)
		r.Get("/{id}", handler.GetSubscription)
		r.Put("/{id}", handler.UpdateSubscription)
		r.Delete("/{id}", handler.DeleteSubscription)
	})

	return r
}
