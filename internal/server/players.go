package server

import (
	"net/http"
	"strings"
)

func (a *App) handlePlayers(w http.ResponseWriter, r *http.Request) {
	players, err := a.store.Players(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "players_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"players": players})
}

func (a *App) handlePlayerAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string `json:"name"`
		Action string `json:"action"`
		Value  string `json:"value"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	action := strings.TrimSpace(req.Action)
	switch action {
	case "op", "deop", "ban", "unban", "gamemode", "kill":
	default:
		writeErr(w, http.StatusBadRequest, "invalid_action", "未知操作")
		return
	}
	if err := a.store.PlayerAction(r.PathValue("id"), req.Name, action, strings.TrimSpace(req.Value)); err != nil {
		writeErr(w, http.StatusConflict, "player_action_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
