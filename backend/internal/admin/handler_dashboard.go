package admin

import (
	"context"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func (h *Handler) GetAdminDashboard(ctx context.Context, request api.GetAdminDashboardRequestObject) (api.GetAdminDashboardResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminDashboard403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	dashboard, err := h.service.GetDashboard(ctx)
	if err != nil {
		return api.GetAdminDashboard500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}
	return api.GetAdminDashboard200JSONResponse{Clients: dashboard.Clients, ActiveInstructors: dashboard.ActiveInstructors, UpcomingLessons: dashboard.UpcomingLessons, CurrentLessons: dashboard.CurrentLessons, ActiveRentals: dashboard.ActiveRentals, OverdueRentals: dashboard.OverdueRentals, ConflictingBookings: dashboard.ConflictingBookings, TotalUnits: dashboard.TotalUnits, AvailableUnits: dashboard.AvailableUnits, IssuedUnits: dashboard.IssuedUnits, MaintenanceUnits: dashboard.MaintenanceUnits}, nil
}
