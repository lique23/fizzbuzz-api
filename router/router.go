package router

import (
	"net/http"
	"github.com/lique23/fizzbuzz-api/handler"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/fizzbuzz", handler.FizzBuzzHandler)
	mux.HandleFunc("/stats", handler.StatsHandlerTopN)
	return mux
}
