package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/hardikkum444/GrimGaurd/utils"
)

/*
 The FilterIp middleware filters out the blacklisted IP's
 from the .env and returns 404 status not found
*/

func FilterIP(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		blacklistedIPs := make(map[string]bool)

		ips := os.Getenv("BLACKLISTED_IPS")
		for _, ip := range strings.Split(ips, ",") {
			blacklistedIPs[ip] = true
		}

		ip := r.RemoteAddr
		ip = strings.Split(ip, ":")[0]

		if blacklistedIPs[ip] {
			utils.LogWarn(l1, l2, "Access attempt from blacklisted IP address; request denied", "IP", ip)
			http.Error(w, "Forbidden", http.StatusNotFound)
			return
		}

		next(w, r)
	}
}
