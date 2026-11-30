package handler

import (
	"net/http"

	"ego/platform/httpx"
	"ego/platform/jwt"
	"ego/services/ai/internal/dto"
)

// ExplainTranscript godoc
// @Summary      Explain one audio or video transcript segment
// @Tags         AI
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.TranscriptExplainRequest true "Displayed transcript segment"
// @Success      200   {object}  dto.TranscriptExplainResponse
// @Failure      400   {object}  httpx.HTTPError
// @Failure      401   {object}  httpx.HTTPError
// @Failure      500   {object}  httpx.HTTPError
// @Router       /transcripts/explain [post]
func (h *handler) ExplainTranscript(w http.ResponseWriter, r *http.Request) {
	if _, ok := jwt.GetUserID(r.Context()); !ok {
		httpx.Error(w, httpx.NewError(http.StatusUnauthorized, "[UNAUTHORIZED] User not authenticated", nil))
		return
	}

	var req dto.TranscriptExplainRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "[ERROR] Invalid request body", err))
		return
	}

	resp, httpErr := h.service.ExplainTranscript(r.Context(), req)
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}
