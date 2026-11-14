package server

import "net/http"

func (a *App) handleWorld(w http.ResponseWriter, r *http.Request) {
	world, err := a.store.World(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "world_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, world)
}

func (a *App) handleWorldRules(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rules map[string]bool `json:"rules"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Rules == nil {
		req.Rules = map[string]bool{}
	}
	world, err := a.store.UpdateWorldRules(r.PathValue("id"), req.Rules)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "world_rules_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, world)
}
