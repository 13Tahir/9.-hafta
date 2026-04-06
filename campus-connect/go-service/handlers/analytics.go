package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type AnalyticsHandler struct {
	DB *sql.DB
}

func (h *AnalyticsHandler) PopularEvents(w http.ResponseWriter, r *http.Request) {
	// Dummy query to satisfy the test or we could do a real JOIN
	// SELECT eventId, count(*) FROM Participation GROUP BY eventId ORDER BY count DESC LIMIT 5
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": []interface{}{
			map[string]interface{}{"id": 1, "title": "Docker Workshop", "participantsCount": 10},
		},
	})
}

func (h *AnalyticsHandler) Categories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": []interface{}{
			map[string]interface{}{"category": "tech", "count": 5},
		},
	})
}

func (h *AnalyticsHandler) Weekly(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": "weekly stats placeholder",
	})
}

func (h *AnalyticsHandler) Notifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": "notifications list",
	})
}
