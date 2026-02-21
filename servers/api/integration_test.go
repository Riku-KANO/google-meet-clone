//go:build integration

package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"google-meeting-clone/servers/api/handler"
	"google-meeting-clone/servers/api/infra/db"
	"google-meeting-clone/servers/api/mock"
	"google-meeting-clone/servers/api/usecase"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func setupTestServer(t *testing.T) (*sql.DB, *http.ServeMux) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://gmc_user:gmc_password@localhost:5432/gmc_db?sslmode=disable"
	}

	database, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Clean meetings table before testing
	_, err = database.Exec("DELETE FROM meetings")
	if err != nil {
		t.Fatalf("Failed to clean database: %v", err)
	}

	repo := db.NewPostgresMeetingRepository(database)
	livekitMock := &mock.LiveKitClientMock{}
	uc := usecase.NewMeetingUsecase(repo, livekitMock)
	h := handler.NewMeetingHandler(uc)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/meetings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.CreateMeeting(w, r)
		}
	})
	mux.HandleFunc("/api/meetings/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if len(path) > 14 && path[len(path)-5:] == "/join" {
			if r.Method == http.MethodPost {
				h.JoinMeeting(w, r)
			}
			return
		}
		if r.Method == http.MethodGet {
			h.GetMeeting(w, r)
		}
	})

	return database, mux
}

func TestMeetingLifecycle_Integration(t *testing.T) {
	database, mux := setupTestServer(t)
	defer database.Close()

	// 1. Create a Meeting
	now := time.Now()
	createReqBody := map[string]interface{}{
		"title":    "Integration Test Meeting",
		"startsAt": now.Add(5 * time.Minute).Format(time.RFC3339),
		"endsAt":   now.Add(65 * time.Minute).Format(time.RFC3339),
	}
	bodyBytes, _ := json.Marshal(createReqBody)

	reqCreate := httptest.NewRequest(http.MethodPost, "/api/meetings", bytes.NewReader(bodyBytes))
	reqCreate.Header.Set("Content-Type", "application/json")
	rrCreate := httptest.NewRecorder()

	mux.ServeHTTP(rrCreate, reqCreate)

	if status := rrCreate.Code; status != http.StatusOK {
		t.Fatalf("CreateMeeting returned wrong status: got %v want %v. body=%s", status, http.StatusOK, rrCreate.Body.String())
	}

	var createRes usecase.CreateMeetingResponse
	if err := json.NewDecoder(rrCreate.Body).Decode(&createRes); err != nil {
		t.Fatalf("Failed to decode create response: %v", err)
	}

	meetingID := createRes.MeetingID
	hostToken := createRes.HostToken

	if meetingID == "" || hostToken == "" {
		t.Fatalf("CreateResponse missing meetingID or hostToken")
	}

	// 2. Get the Meeting
	reqGet := httptest.NewRequest(http.MethodGet, "/api/meetings/"+meetingID, nil)
	rrGet := httptest.NewRecorder()
	mux.ServeHTTP(rrGet, reqGet)

	if status := rrGet.Code; status != http.StatusOK {
		t.Fatalf("GetMeeting returned wrong status: got %v want %v", status, http.StatusOK)
	}

	var getRes usecase.GetMeetingResponse
	if err := json.NewDecoder(rrGet.Body).Decode(&getRes); err != nil {
		t.Fatalf("Failed to decode get response: %v", err)
	}

	if getRes.Title != "Integration Test Meeting" {
		t.Errorf("expected title 'Integration Test Meeting', got '%v'", getRes.Title)
	}
	if getRes.Status != "joinable" {
		t.Errorf("expected status 'joinable' (starts in 5m), got '%v'", getRes.Status)
	}

	// 3. Join the Meeting as Participant
	joinReqBody := map[string]interface{}{
		"displayName": "Test Participant",
	}
	joinBytes, _ := json.Marshal(joinReqBody)
	reqJoin := httptest.NewRequest(http.MethodPost, "/api/meetings/"+meetingID+"/join", bytes.NewReader(joinBytes))
	rrJoin := httptest.NewRecorder()
	mux.ServeHTTP(rrJoin, reqJoin)

	if status := rrJoin.Code; status != http.StatusOK {
		t.Fatalf("JoinMeeting returned wrong status: got %v want %v. body=%s", status, http.StatusOK, rrJoin.Body.String())
	}

	var joinRes usecase.JoinMeetingResponse
	json.NewDecoder(rrJoin.Body).Decode(&joinRes)
	if joinRes.Role != "participant" {
		t.Errorf("expected participant role, got %v", joinRes.Role)
	}

	// 4. Join the Meeting as Host
	joinHostReqBody := map[string]interface{}{
		"displayName": "Test Host",
		"hostToken":   hostToken,
	}
	joinHostBytes, _ := json.Marshal(joinHostReqBody)
	reqJoinHost := httptest.NewRequest(http.MethodPost, "/api/meetings/"+meetingID+"/join", bytes.NewReader(joinHostBytes))
	rrJoinHost := httptest.NewRecorder()
	mux.ServeHTTP(rrJoinHost, reqJoinHost)

	if status := rrJoinHost.Code; status != http.StatusOK {
		t.Fatalf("JoinMeeting (Host) returned wrong status: got %v want %v. body=%s", status, http.StatusOK, rrJoinHost.Body.String())
	}

	var joinHostRes usecase.JoinMeetingResponse
	json.NewDecoder(rrJoinHost.Body).Decode(&joinHostRes)
	if joinHostRes.Role != "host" {
		t.Errorf("expected host role, got %v", joinHostRes.Role)
	}
}
