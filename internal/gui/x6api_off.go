//go:build !relayonly

package gui

import "net/http"

func harnessRoutes(mux *http.ServeMux, w Windows) {}
