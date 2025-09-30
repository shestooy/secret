package handlers

import (
	"net/http"
)

func (r *UserHandler) DashBoard(res http.ResponseWriter, _ *http.Request) {
	resp := r.Storage.Get()

	raw, err := resp.MarshalJSON()
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusOK)
	_, _ = res.Write(raw)
}
