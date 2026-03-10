package httpapi

import "net/http"

func NewRouter(handlers *Handlers) http.Handler {
	if handlers == nil {
		return http.NewServeMux()
	}
	return handlers.Router()
}
