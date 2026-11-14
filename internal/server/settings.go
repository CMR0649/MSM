package server

import (
	"net/http"
)

func (a *App) handleServerSettings(w http.ResponseWriter, r *http.Request) {
	props, memory, err := a.store.Settings(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"properties": props,
		"memoryMB":   memory,
	})
}

func (a *App) handleUpdateServerSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Properties map[string]string `json:"properties"`
		MemoryMB   int               `json:"memoryMB"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Properties == nil {
		req.Properties = map[string]string{}
	}
	srv, err := a.store.UpdateSettings(r.PathValue("id"), req.Properties, req.MemoryMB)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "settings_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, srv)
}
