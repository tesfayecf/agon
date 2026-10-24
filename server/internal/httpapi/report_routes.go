package httpapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/tesfayecf/agon/server/internal/report"
)

func registerReportRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("GET /api/reports", func(w http.ResponseWriter, r *http.Request) {
		reports, err := report.List(r.Context(), db)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"reports": reports})
	})

	// A report with the sessions it scheduled that are still on the calendar.
	mux.HandleFunc("GET /api/reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		rep, sessions, err := report.Get(r.Context(), db, r.PathValue("id"))
		if err != nil {
			writeReportError(w, err)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"report": rep, "sessions": sessions})
	})

	// File a report, optionally rewriting the schedule from today onwards. Mirrors the
	// MCP create_report tool.
	mux.HandleFunc("POST /api/reports", func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			WriteError(w, http.StatusInternalServerError, "database not available")
			return
		}
		var req report.Input
		if !DecodeJSON(w, r, &req) {
			return
		}
		rep, sessions, err := report.Create(r.Context(), db, req, report.Today())
		if err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		WriteJSON(w, http.StatusCreated, map[string]any{"report": rep, "sessions": sessions})
	})

	// Delete a report; the sessions it scheduled stay on the calendar.
	mux.HandleFunc("DELETE /api/reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := report.Delete(r.Context(), db, id); err != nil {
			writeReportError(w, err)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
	})
}

func writeReportError(w http.ResponseWriter, err error) {
	if errors.Is(err, report.ErrNotFound) {
		WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	WriteError(w, http.StatusInternalServerError, err.Error())
}
