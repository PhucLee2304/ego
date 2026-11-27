package handler

import (
	"net/http"

	"ego/platform/httpx"
	"ego/platform/jwt"
	"ego/services/ai/internal/dto"
)

// AnalyzeErrorDNA godoc
// @Summary      Analyze a submitted exam's mistakes and suggest real grammar units
// @Tags         AI
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.ErrorDNARequest true "Submitted exam analysis context"
// @Success      200   {object}  dto.ErrorDNAResponse
// @Failure      400   {object}  httpx.HTTPError
// @Failure      401   {object}  httpx.HTTPError
// @Failure      502   {object}  httpx.HTTPError
// @Router       /error-dna [post]
func (h *handler) AnalyzeErrorDNA(w http.ResponseWriter, r *http.Request) {
	if _, ok := jwt.GetUserID(r.Context()); !ok {
		httpx.Error(w, httpx.NewError(http.StatusUnauthorized, "[UNAUTHORIZED] User not authenticated", nil))
		return
	}
	var req dto.ErrorDNARequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "[ERROR] Invalid request body", err))
		return
	}
	resp, httpErr := h.service.AnalyzeErrorDNA(r.Context(), req)
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}
