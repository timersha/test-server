package api

import (
	"context"
	"net/http"
	"reflect"
	"runtime"
	l "stackbridge/internal/logger"

	_ "stackbridge/docs"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func SetupRouter(ctx context.Context, h *SubscriptionsHandler) http.Handler {

	r := chi.NewRouter()

	r.Get("/swagger/*", Swagger)

	r.Route("/api", func(r chi.Router) {
		r.Get("/subscriptions", h.GetSubscriptions)
		r.Get("/subscription", h.GetSubscription)
		r.Post("/subscriptions", h.CreateSubscription)
		r.Put("/subscriptions", h.UpdateSubscription)
		r.Delete("/subscriptions", h.DeleteSubscription)
		r.Post("/subscriptions/sum", h.GetSubscriptionsSum)
	})

	logRoutes(ctx, r)

	return r
}

func Swagger(w http.ResponseWriter, r *http.Request) {
	swaggerHandler := httpSwagger.Handler(
		httpSwagger.URL(
			"/swagger/doc.json",
		),
	)
	swaggerHandler.ServeHTTP(w, r)
}

func logRoutes(ctx context.Context, r *chi.Mux) {
	err := chi.Walk(r,
		func(method string, route string, handler http.Handler, _ ...func(http.Handler) http.Handler) error {
			name := runtime.FuncForPC(reflect.ValueOf(handler).Pointer()).Name()
			l.Infof(ctx, "%s : %s : %s", method, route, name)
			return nil
		},
	)

	if err != nil {
		l.Error(ctx, err.Error())
	}
}
