package handler

import (
	"net/http"

	"ego/platform/jwt"
	"ego/services/ai/internal/service"
)

type Handler interface {
	RegisterRoutes(mux *http.ServeMux, mw *jwt.AuthMiddleware)
	Chat(w http.ResponseWriter, r *http.Request)
	ListConversations(w http.ResponseWriter, r *http.Request)
	GetConversation(w http.ResponseWriter, r *http.Request)
	DeleteConversation(w http.ResponseWriter, r *http.Request)
	ExplainWord(w http.ResponseWriter, r *http.Request)
	ExplainGrammar(w http.ResponseWriter, r *http.Request)
	ExplainText(w http.ResponseWriter, r *http.Request)
	ExplainTranscript(w http.ResponseWriter, r *http.Request)
	AnalyzeErrorDNA(w http.ResponseWriter, r *http.Request)
	CreateStudyPlan(w http.ResponseWriter, r *http.Request)
}

type handler struct {
	service service.Service
}

func New(s service.Service) Handler {
	return &handler{service: s}
}

func (h *handler) RegisterRoutes(mux *http.ServeMux, mw *jwt.AuthMiddleware) {
	mux.HandleFunc("POST /chat", mw.Handle(h.Chat))
	mux.HandleFunc("GET /chat/conversations", mw.Handle(h.ListConversations))
	mux.HandleFunc("GET /chat/conversations/{id}", mw.Handle(h.GetConversation))
	mux.HandleFunc("DELETE /chat/conversations/{id}", mw.Handle(h.DeleteConversation))
	mux.HandleFunc("POST /words/explain", mw.Handle(h.ExplainWord))
	mux.HandleFunc("POST /grammar/explain", mw.Handle(h.ExplainGrammar))
	mux.HandleFunc("POST /text/explain", mw.Handle(h.ExplainText))
	mux.HandleFunc("POST /transcripts/explain", mw.Handle(h.ExplainTranscript))
	mux.HandleFunc("POST /error-dna", mw.Handle(h.AnalyzeErrorDNA))
	mux.HandleFunc("POST /study-plan", mw.Handle(h.CreateStudyPlan))
}
