package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/anukraticodes/goapi/api"
	"github.com/anukraticodes/goapi/internal/tools"
	"github.com/go-chi/chi/v5"

	// "github.com/gorilla/schema"
	log "github.com/sirupsen/logrus"
)

func GetCoinBalance(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username") // ← get from path param
	log.Infof("username from path: %s", username)

	if username == "" {
		api.InternalErrorHandler(w)
		return
	}

	var database tools.DatabaseInterface
	database, err := tools.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	tokenDetails := database.GetUserCoins(username)
	if tokenDetails == nil {
		log.Warnf("No coins found for user: %s", username)
		api.InternalErrorHandler(w)
		return
	}

	response := api.CoinBalanceResponse{
		Balance: tokenDetails.Coins,
		Code:    http.StatusOK,
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Error(err)
		api.InternalErrorHandler(w)
		return
	}
}
