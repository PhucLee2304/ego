package handler

import (
	"net/http"

	"ego/platform/httpx"
	"ego/platform/jwt"
	"ego/services/ai/internal/dto"
)

// CreateStudyPlan godoc
// @Summary      Create a personal study plan from summarized mock exam history
// @Tags         AI
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.StudyPlanRequest true "Aggregated mock exam results"
// @Success      200   {object}  dto.StudyPlanResponse
// @Failure      400   {object}  httpx.HTTPError
// @Failure      401   {object}  httpx.HTTPError
// @Failure      502   {object}  httpx.HTTPError
// @Router       /study-plan [post]
func (h *handler) CreateStudyPlan(w http.ResponseWriter, r *http.Request) {
	if _, ok := jwt.GetUserID(r.Context()); !ok {
		httpx.Error(w, httpx.NewError(http.StatusUnauthorized, "[UNAUTHORIZED] User not authenticated", nil))
		return
	}
	var req dto.StudyPlanRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "[ERROR] Invalid request body", err))
		return
	}
	resp, httpErr := h.service.CreateStudyPlan(r.Context(), req)
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}
