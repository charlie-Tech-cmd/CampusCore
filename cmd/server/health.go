package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

func readinessHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if db == nil {
			writeReadinessResponse(w, http.StatusServiceUnavailable, "not_ready")
			return
		}
		if err := db.PingContext(ctx); err != nil {
			slog.Warn("database readiness check failed", "error", err)
			writeReadinessResponse(w, http.StatusServiceUnavailable, "not_ready")
			return
		}

		writeReadinessResponse(w, http.StatusOK, "ready")
	}
}

func writeReadinessResponse(w http.ResponseWriter, status int, value string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": value}); err != nil {
		slog.Warn("failed to write readiness response", "error", err)
	}
}
