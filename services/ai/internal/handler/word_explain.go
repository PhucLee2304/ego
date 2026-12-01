package handler

import (
	"net/http"

	"ego/platform/httpx"
	"ego/platform/jwt"
	"ego/services/ai/internal/dto"
)

// ExplainWord godoc
// @Summary      AI giải thích từ vựng
// @Description  Giải thích cách dùng từ dựa trên dữ liệu từ điển do client cung cấp
// @Tags         AI
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.WordExplainRequest   true  "Word explain request"
// @Success      200   {object}  dto.WordExplainResponse
// @Failure      400   {object}  httpx.HTTPError
// @Failure      401   {object}  httpx.HTTPError
// @Failure      500   {object}  httpx.HTTPError
// @Router       /words/explain [post]
func (h *handler) ExplainWord(w http.ResponseWriter, r *http.Request) {
	_, ok := jwt.GetUserID(r.Context())
	if !ok {
		httpx.Error(w, httpx.NewError(http.StatusUnauthorized, "[UNAUTHORIZED] User not authenticated", nil))
		return
	}

	var req dto.WordExplainRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "[ERROR] Invalid request body", err))
		return
	}

	resp, httpErr := h.service.ExplainWord(r.Context(), req)
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}

	httpx.JSON(w, http.StatusOK, resp)
}
