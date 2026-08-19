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
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	version, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil {
		http.Error(w, "invalid version", http.StatusBadRequest)
		return
	}
	snapshot, err := reviewStore.Close(version)
	if errors.Is(err, charging.ErrReviewConflict) {
		w.Header().Set("ETag", strconv.Itoa(snapshot.Version))
		http.Error(w, "version conflict", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", strconv.Itoa(snapshot.Version))
	w.WriteHeader(http.StatusNoContent)
}
