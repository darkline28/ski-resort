package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"log/slog"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func isAdmin(ctx context.Context) bool {
	role, ok := middleware.RoleFromContext(ctx)
	return ok && role == "admin"
}

func apiError(err error) api.Error {
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
		return api.Error{Error: "invalid_input", Message: "Некорректные данные запроса"}
	case errors.Is(err, ErrNotFound):
		return api.Error{Error: "not_found", Message: "Ресурс не найден"}
	case errors.Is(err, ErrConflict), errors.Is(err, ErrInvalidTransition):
		return api.Error{Error: "conflict", Message: "Операция конфликтует с текущим состоянием данных"}
	default:
		slog.Error("admin operation failed", "error", err)
		return api.Error{Error: "internal_error", Message: "Внутренняя ошибка сервера"}
	}
}
