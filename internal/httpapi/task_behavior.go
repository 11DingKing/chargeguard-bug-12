package httpapi

import (
	"chargeguard/internal/charging"
	"errors"
	"net/http"
	"strconv"
)

var reviewStore = charging.NewReviewStore()

func ResetTaskHTTPState() { reviewStore = charging.NewReviewStore() }
func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	version, _ := strconv.Atoi(r.URL.Query().Get("version"))
	_, err := reviewStore.Close(version)
	if errors.Is(err, charging.ErrReviewConflict) {
		http.Error(w, "version conflict", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
