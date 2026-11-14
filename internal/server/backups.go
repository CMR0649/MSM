package server

import (
	"net/http"
)

func (a *App) handleBackups(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.Backups(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "backups_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": items})
}

func (a *App) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	info, err := a.store.CreateBackup(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusConflict, "backup_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (a *App) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteBackup(r.PathValue("id"), r.URL.Query().Get("name")); err != nil {
		writeErr(w, http.StatusBadRequest, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := a.store.RestoreBackup(r.PathValue("id"), req.Name); err != nil {
		writeErr(w, http.StatusConflict, "restore_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
