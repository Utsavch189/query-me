package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Utsavch189/QueryMe/config"
	"github.com/Utsavch189/QueryMe/internal/clustermanager"
	"github.com/Utsavch189/QueryMe/internal/models"
)

func queryManager(c *models.Cluster, query string) *models.Response {
	key := query
	if val, found := config.QueryCache.Get(key); found {
		return &models.Response{
			Result: val,
			Cached: true,
		}
	}

	r := clustermanager.GetLowestLatencyReplica(c)
	start := time.Now()

	rows, err := r.DB.Query(query)
	if err != nil {
		return &models.Response{
			Error:          err.Error(),
			Replica:        r.Name,
			ReplicaLatency: r.AvgLatency,
		}
	}
	r.UpdateLatency(time.Since(start))
	cols, _ := rows.Columns()
	result := make([]map[string]any, 0)

	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}

		rows.Scan(ptrs...)

		rowMap := make(map[string]any)
		for i, col := range cols {
			val := values[i]

			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		result = append(result, rowMap)
	}

	config.QueryCache.SetWithTTL(key, result, 1, 5*time.Minute)
	return &models.Response{
		Result:         result,
		Replica:        r.Name,
		ReplicaLatency: r.AvgLatency,
		Cached:         false,
	}
}

func QueryHandler(w http.ResponseWriter, r *http.Request, c *models.Cluster) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload models.QueryPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	query := strings.TrimSpace(payload.Query)
	if query == "" {
		http.Error(w, "query cannot be empty", 400)
		return
	}

	if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(query)), "SELECT") {
		http.Error(w, "only SELECT allowed", http.StatusForbidden)
		return
	}

	resp := queryManager(c, query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
