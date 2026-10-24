package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tesfayecf/agon/server/internal/config"
)

func newTestServer(t *testing.T) *http.Server {
	t.Helper()
	dbPath := t.TempDir() + "/test.db"
	return NewServer(config.Config{
		AllowedOrigins: []string{"http://localhost:3000"},
		Database: config.DatabaseConfig{
			Enabled: true,
			Path:    dbPath,
		},
		HTTP: config.HTTPConfig{
			ReadHeaderTimeout: time.Second,
			ReadTimeout:       time.Second,
			WriteTimeout:      time.Second,
			IdleTimeout:       time.Second,
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestGoalCreateUpdateProgressAndDelete(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	createReq := httptest.NewRequest(http.MethodPost, "/api/goals", strings.NewReader(`{"type":"weekly_distance","targetMeters":40000}`))
	createResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}

	var created GoalWithProgress
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created goal: %v", err)
	}
	if created.TargetMeters != 40000 || created.PercentComplete != 0 {
		t.Fatalf("unexpected created goal: %+v", created)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/goals", nil)
	listResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK || !strings.Contains(listResp.Body.String(), created.ID) {
		t.Fatalf("expected goal in list, got %d: %s", listResp.Code, listResp.Body.String())
	}

	updateReq := httptest.NewRequest(http.MethodPut, "/api/goals/"+created.ID, strings.NewReader(`{"targetMeters":50000,"active":true}`))
	updateResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200 updating goal, got %d: %s", updateResp.Code, updateResp.Body.String())
	}
	var updated GoalWithProgress
	_ = json.Unmarshal(updateResp.Body.Bytes(), &updated)
	if updated.TargetMeters != 50000 {
		t.Fatalf("expected updated target 50000, got %v", updated.TargetMeters)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/goals/"+created.ID, nil)
	deleteResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting goal, got %d", deleteResp.Code)
	}

	listReq2 := httptest.NewRequest(http.MethodGet, "/api/goals", nil)
	listResp2 := httptest.NewRecorder()
	server.Handler.ServeHTTP(listResp2, listReq2)
	if strings.Contains(listResp2.Body.String(), created.ID) {
		t.Fatalf("expected goal to be removed from list, got %s", listResp2.Body.String())
	}
}

func TestGoalCreationRejectsInvalidType(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/goals", strings.NewReader(`{"type":"bogus","targetMeters":1000}`))
	resp := httptest.NewRecorder()
	server.Handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid goal type, got %d", resp.Code)
	}
}

func TestDashboardGoalsFieldIsNeverNullWithNoGoals(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	resp := httptest.NewRecorder()
	server.Handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if strings.Contains(resp.Body.String(), `"goals":null`) {
		t.Fatalf("expected an empty array, not null, for goals with none defined: %s", resp.Body.String())
	}
}

func TestCalendarWeekNeverReturnsNullArraysForEmptyDays(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/calendar/week?date=2026-09-09", nil)
	resp := httptest.NewRecorder()
	server.Handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if strings.Contains(resp.Body.String(), `"completed":null`) || strings.Contains(resp.Body.String(), `"planned":null`) {
		t.Fatalf("expected empty arrays, not null, for days without data: %s", resp.Body.String())
	}
}

func TestPlannedSessionCRUDAndCalendarWeek(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	createBody := `{"date":"2026-09-09","trainingType":"tempo","title":"Tempo run","targetDistanceMeters":10000}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/schedule/planned", strings.NewReader(createBody))
	createResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating planned session, got %d: %s", createResp.Code, createResp.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(createResp.Body.Bytes(), &created)
	if created.ID == "" {
		t.Fatalf("expected planned session id")
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/schedule/planned?start=2026-09-01&end=2026-09-30", nil)
	listResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK || !strings.Contains(listResp.Body.String(), "Tempo run") {
		t.Fatalf("expected planned session in range list, got %d: %s", listResp.Code, listResp.Body.String())
	}

	weekReq := httptest.NewRequest(http.MethodGet, "/api/calendar/week?date=2026-09-09", nil)
	weekResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(weekResp, weekReq)
	if weekResp.Code != http.StatusOK {
		t.Fatalf("expected 200 for calendar week, got %d: %s", weekResp.Code, weekResp.Body.String())
	}
	var weekPayload struct {
		WeekStart string `json:"weekStart"`
		Days      []struct {
			Date    string `json:"date"`
			Planned []struct {
				Title  string `json:"title"`
				Source string `json:"source"`
			} `json:"planned"`
		} `json:"days"`
	}
	if err := json.Unmarshal(weekResp.Body.Bytes(), &weekPayload); err != nil {
		t.Fatalf("decode calendar week: %v", err)
	}
	if weekPayload.WeekStart != "2026-09-07" {
		t.Fatalf("expected week to start Monday 2026-09-07, got %s", weekPayload.WeekStart)
	}
	found := false
	for _, day := range weekPayload.Days {
		if day.Date != "2026-09-09" {
			continue
		}
		for _, p := range day.Planned {
			if p.Title == "Tempo run" && p.Source == "manual" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected explicit planned session to appear in calendar week: %+v", weekPayload)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/schedule/planned/"+created.ID, nil)
	deleteResp := httptest.NewRecorder()
	server.Handler.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting planned session, got %d", deleteResp.Code)
	}
}

func TestReportScheduleDrivesCalendar(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		resp := httptest.NewRecorder()
		server.Handler.ServeHTTP(resp, req)
		return resp
	}
	// Reports may only change the schedule from today onwards, so work in next week.
	now := time.Now().UTC()
	monday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 7-(int(now.Weekday())+6)%7)
	day := func(offset int) string { return monday.AddDate(0, 0, offset).Format("2006-01-02") }
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	// The report link cannot be set by hand.
	if resp := do(http.MethodPost, "/api/schedule/planned", `{"date":"`+day(1)+`","title":"Manual easy","reportId":"forged"}`); resp.Code != http.StatusCreated || strings.Contains(resp.Body.String(), "forged") {
		t.Fatalf("expected 201 without report link creating manual session, got %d: %s", resp.Code, resp.Body.String())
	}
	if resp := do(http.MethodPost, "/api/schedule/planned", `{"date":"`+day(1)+`","intensity":"max"}`); resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown intensity, got %d", resp.Code)
	}

	for name, body := range map[string]string{
		"malformed JSON": `{"title":`,
		"missing body":   `{"title":"No body"}`,
		"past window":    `{"title":"T","body":"B","schedule":{"from":"` + yesterday + `","sessions":[]}}`,
		"outside window": `{"title":"T","body":"B","schedule":{"from":"` + day(0) + `","to":"` + day(6) + `","sessions":[{"date":"` + day(7) + `"}]}}`,
	} {
		if resp := do(http.MethodPost, "/api/reports", body); resp.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d: %s", name, resp.Code, resp.Body.String())
		}
	}

	resp := do(http.MethodPost, "/api/reports", `{"title":"Week review","summary":"Fresh.","body":"## Load\nFine.","author":"test-agent",
		"schedule":{"from":"`+day(0)+`","to":"`+day(6)+`","sessions":[{"date":"`+day(5)+`","title":"Long"},{"date":"`+day(2)+`","title":"Tempo","intensity":"hard"}]}}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating report, got %d: %s", resp.Code, resp.Body.String())
	}
	var created struct {
		Report struct {
			ID              string `json:"id"`
			SessionsAdded   int    `json:"sessionsAdded"`
			SessionsRemoved int    `json:"sessionsRemoved"`
		} `json:"report"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if created.Report.SessionsAdded != 2 || created.Report.SessionsRemoved != 1 {
		t.Fatalf("expected 2 added and the manual session removed, got %+v", created.Report)
	}
	id := created.Report.ID

	weekEntries := func() string {
		resp := do(http.MethodGet, "/api/calendar/week?date="+day(0), "")
		var payload struct {
			Days []struct {
				Planned []struct {
					Title    string `json:"title"`
					Source   string `json:"source"`
					ReportID string `json:"reportId"`
				} `json:"planned"`
			} `json:"days"`
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode calendar: %v", err)
		}
		entries := []string{}
		for _, d := range payload.Days {
			for _, p := range d.Planned {
				entries = append(entries, p.Title+"/"+p.Source+"/"+p.ReportID)
			}
		}
		return strings.Join(entries, ",")
	}
	if got, want := weekEntries(), "Tempo/report/"+id+",Long/report/"+id; got != want {
		t.Fatalf("expected report sessions in calendar, got %q want %q", got, want)
	}

	monthResp := do(http.MethodGet, "/api/calendar/planned?start="+day(0)+"&end="+day(6), "")
	if monthResp.Code != http.StatusOK || !strings.Contains(monthResp.Body.String(), `"date":"`+day(2)+`"`) || strings.Contains(monthResp.Body.String(), `"date":"`+day(1)+`"`) {
		t.Fatalf("expected planned days from the report only, got %d: %s", monthResp.Code, monthResp.Body.String())
	}
	if resp := do(http.MethodGet, "/api/calendar/planned?start="+day(6)+"&end="+day(0), ""); resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for reversed range, got %d", resp.Code)
	}

	if body := do(http.MethodGet, "/api/reports", "").Body.String(); !strings.Contains(body, `"id":"`+id+`"`) {
		t.Fatalf("expected report in list, got %s", body)
	}
	if body := do(http.MethodGet, "/api/reports/"+id, "").Body.String(); !strings.Contains(body, `"title":"Tempo"`) || !strings.Contains(body, `"body":"## Load\nFine."`) {
		t.Fatalf("expected report detail with its sessions, got %s", body)
	}
	if resp := do(http.MethodGet, "/api/reports/missing", ""); resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown report, got %d", resp.Code)
	}

	// Deleting the report keeps its sessions on the calendar.
	if resp := do(http.MethodDelete, "/api/reports/"+id, ""); resp.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting report, got %d: %s", resp.Code, resp.Body.String())
	}
	if got := weekEntries(); got != "Tempo/manual/,Long/manual/" {
		t.Fatalf("expected unlinked sessions after deleting the report, got %q", got)
	}
	if resp := do(http.MethodDelete, "/api/reports/"+id, ""); resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 deleting twice, got %d", resp.Code)
	}
}
