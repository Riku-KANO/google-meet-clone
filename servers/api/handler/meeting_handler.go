package handler

import (
	"encoding/json"
	"google-meeting-clone/servers/api/usecase"
	"net/http"
	"strings"
	"time"
)

type MeetingHandler struct {
	usecase usecase.MeetingUsecase
}

func NewMeetingHandler(u usecase.MeetingUsecase) *MeetingHandler {
	return &MeetingHandler{usecase: u}
}

func (h *MeetingHandler) CreateMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Title    string    `json:"title"`
		StartsAt time.Time `json:"startsAt"`
		EndsAt   time.Time `json:"endsAt"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	res, err := h.usecase.CreateMeeting(r.Context(), req.Title, req.StartsAt, req.EndsAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *MeetingHandler) GetMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	meetingID := parts[3] // /api/meetings/{id}

	res, err := h.usecase.GetMeeting(r.Context(), meetingID)
	if err != nil {
		if err.Error() == "meeting not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *MeetingHandler) JoinMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	meetingID := parts[3] // /api/meetings/{id}/join

	var req struct {
		DisplayName string `json:"displayName"`
		HostToken   string `json:"hostToken"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	res, err := h.usecase.JoinMeeting(r.Context(), meetingID, req.DisplayName, req.HostToken)
	if err != nil {
		if err.Error() == "meeting not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err.Error() == "invalid host token" || err.Error() == "meeting is not joinable" {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
