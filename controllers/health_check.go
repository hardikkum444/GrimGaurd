package controllers

import (
	"net/http"

	"github.com/hardikkum444/GrimGaurd/utils"
)

func CheckHealth(w http.ResponseWriter, r *http.Request) {
	if err := utils.WriteJSON(w, http.StatusOK, "server is healthy"); err != nil {
		http.Error(w, "server is not healthy "+err.Error(), http.StatusInternalServerError)
	}
}
