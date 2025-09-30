package handlers

import "net/http"

func (r *UserHandler) Index(res http.ResponseWriter, _ *http.Request) {
	err := r.Tmpl.ExecuteTemplate(res, "index.html", nil)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
}
