package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/amirsafin/search-trends/internal/stoplist"
	"github.com/amirsafin/search-trends/internal/window"
)

type Handler struct {
	w  *window.Window
	sl *stoplist.Manager
}

func New(w *window.Window, sl *stoplist.Manager) *Handler {
	return &Handler{w: w, sl: sl}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /top", h.top)
	mux.HandleFunc("GET /stop-list", h.listStopWords)
	mux.HandleFunc("POST /stop-list", h.addStopWord)
	mux.HandleFunc("DELETE /stop-list/{word}", h.removeStopWord)
}

func (h *Handler) top(w http.ResponseWriter, r *http.Request) {
	n := 10
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 100 {
			n = parsed
		}
	}

	result := h.w.Top(n)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("api: encode error: %v", err)
	}
}

func (h *Handler) listStopWords(w http.ResponseWriter, r *http.Request) {
	words := h.sl.List()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(words)
}

func (h *Handler) addStopWord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Word string `json:"word"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Word == "" {
		http.Error(w, `{"error":"'word' field required"}`, http.StatusBadRequest)
		return
	}

	h.sl.Add(req.Word)
	h.w.SetStoplist(h.sl.Snapshot())

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "added", "word": req.Word})
}

func (h *Handler) removeStopWord(w http.ResponseWriter, r *http.Request) {
	word := r.PathValue("word")
	if word == "" {
		http.Error(w, `{"error":"word path parameter required"}`, http.StatusBadRequest)
		return
	}

	h.sl.Remove(word)
	h.w.SetStoplist(h.sl.Snapshot())

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "removed", "word": word})
}
