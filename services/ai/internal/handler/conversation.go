package handler

import (
	"net/http"

	"ego/platform/httpx"
	"ego/platform/jwt"
	"ego/services/ai/internal/dto"
)

// ListConversations godoc
// @Summary List the current user's AI Tutor conversations
// @Tags AI
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} dto.ConversationsResponse
// @Failure 400 {object} httpx.HTTPError
// @Failure 401 {object} httpx.HTTPError
// @Failure 500 {object} httpx.HTTPError
// @Router /chat/conversations [get]
func (h *handler) ListConversations(w http.ResponseWriter, r *http.Request) {
	userID, _ := jwt.GetUserID(r.Context())
	query, ok := chatPageQuery(w, r)
	if !ok {
		return
	}
	var resp *dto.ConversationsResponse
	resp, httpErr := h.service.ListConversations(r.Context(), userID, int(query.Page), int(query.PageSize))
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// GetConversation godoc
// @Summary Get an AI Tutor conversation and a page of messages
// @Description Messages are returned oldest first within a page; page 1 contains the latest messages.
// @Tags AI
// @Produce json
// @Security BearerAuth
// @Param id path int true "Conversation ID"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} dto.ConversationResponse
// @Failure 400 {object} httpx.HTTPError
// @Failure 401 {object} httpx.HTTPError
// @Failure 404 {object} httpx.HTTPError
// @Failure 500 {object} httpx.HTTPError
// @Router /chat/conversations/{id} [get]
func (h *handler) GetConversation(w http.ResponseWriter, r *http.Request) {
	userID, _ := jwt.GetUserID(r.Context())
	id, ok := chatPathID(w, r)
	if !ok {
		return
	}
	query, ok := chatPageQuery(w, r)
	if !ok {
		return
	}
	var resp *dto.ConversationResponse
	resp, httpErr := h.service.GetConversation(r.Context(), userID, id, int(query.Page), int(query.PageSize))
	if httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// DeleteConversation godoc
// @Summary Delete an AI Tutor conversation and its messages
// @Tags AI
// @Security BearerAuth
// @Param id path int true "Conversation ID"
// @Success 204
// @Failure 400 {object} httpx.HTTPError
// @Failure 401 {object} httpx.HTTPError
// @Failure 404 {object} httpx.HTTPError
// @Failure 500 {object} httpx.HTTPError
// @Router /chat/conversations/{id} [delete]
func (h *handler) DeleteConversation(w http.ResponseWriter, r *http.Request) {
	userID, _ := jwt.GetUserID(r.Context())
	id, ok := chatPathID(w, r)
	if !ok {
		return
	}
	if httpErr := h.service.DeleteConversation(r.Context(), userID, id); httpErr != nil {
		httpx.Error(w, httpErr)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func chatPathID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := httpx.ParsePathID(r, "id")
	if err != nil || id == 0 {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "invalid conversation ID", err))
		return 0, false
	}
	return id, true
}

func chatPageQuery(w http.ResponseWriter, r *http.Request) (httpx.PaginationQuery, bool) {
	var query httpx.PaginationQuery
	if err := httpx.DecodeQuery(r, &query); err != nil {
		httpx.Error(w, httpx.NewError(http.StatusBadRequest, "invalid pagination", err))
		return query, false
	}
	query.Normalize()
	return query, true
}
