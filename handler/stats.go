package handler

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"github.com/lique23/fizzbuzz-api/model"
)

func StatsHandlerTopN(w http.ResponseWriter, r *http.Request) {
	top := 1
	if t := r.URL.Query().Get("top"); t != "" {
		if val, err := strconv.Atoi(t); err == nil && val > 0 {
			top = val
		}
	}

	stats.RLock()
	defer stats.RUnlock()

	if len(stats.data) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	type statPair struct {
		Request model.FizzBuzzRequest `json:"request"`
		Hits    int                   `json:"hits"`
	}
	var pairs []statPair
	for req, hits := range stats.data {
		pairs = append(pairs, statPair{req, hits})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Hits > pairs[j].Hits
	})

	if len(pairs) > top {
		pairs = pairs[:top]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pairs)
}
