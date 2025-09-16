package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/lique23/fizzbuzz-api/model"
	"github.com/lique23/fizzbuzz-api/service"
)

var stats = struct {
	sync.RWMutex
	data map[model.FizzBuzzRequest]int
}{data: make(map[model.FizzBuzzRequest]int)}

func FizzBuzzHandler(w http.ResponseWriter, r *http.Request) {
	var req model.FizzBuzzRequest

	if r.Method == http.MethodGet {
		q := r.URL.Query()
		var err error
		if req.Int1, err = strconv.Atoi(q.Get("int1")); err != nil {
			http.Error(w, "invalid int1", http.StatusBadRequest)
			return
		}
		if req.Int2, err = strconv.Atoi(q.Get("int2")); err != nil {
			http.Error(w, "invalid int2", http.StatusBadRequest)
			return
		}
		if req.Limit, err = strconv.Atoi(q.Get("limit")); err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		req.Str1 = q.Get("str1")
		req.Str2 = q.Get("str2")
	} else if r.Method == http.MethodPost {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
	} else {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if req.Int1 <= 0 || req.Int2 <= 0 || req.Limit <= 0 || req.Str1 == "" || req.Str2 == "" {
		http.Error(w, "all fields must be positive/non-empty", http.StatusBadRequest)
		return
	}

	var result []string
	if req.Limit > 1_000_000 {
		result = service.GenerateFizzBuzzConcurrent(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)
	} else {
		result = service.GenerateFizzBuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)
	}

	stats.Lock()
	stats.data[req]++
	stats.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
