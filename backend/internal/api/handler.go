package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"udp-recorder/internal/config"
	"udp-recorder/internal/storage"
)

type APIHandler struct {
	storage *storage.StorageManager
}

func NewAPIHandler(sm *storage.StorageManager) *APIHandler {
	return &APIHandler{storage: sm}
}

func (h *APIHandler) RegisterRoutes() {
	http.HandleFunc("/api/config", h.handleConfig)
	http.HandleFunc("/api/files", h.handleFiles)
	http.HandleFunc("/api/files/delete", h.handleDeleteFile)
}

func (h *APIHandler) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode(config.GetConfig())
		return
	}

	if r.Method == http.MethodPost {
		var cfg config.Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := config.SaveConfig(&cfg); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(config.GetConfig())
		return
	}
}

func (h *APIHandler) handleFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(h.storage.SessionDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var files []map[string]interface{}
	for _, entry := range entries {
		info, _ := entry.Info()
		files = append(files, map[string]interface{}{
			"name": entry.Name(),
			"size": info.Size(),
			"time": info.ModTime(),
		})
	}
	json.NewEncoder(w).Encode(files)
}

func (h *APIHandler) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fileName := r.URL.Query().Get("name")
	if fileName == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	path := filepath.Join(h.storage.SessionDir, fileName)
	if err := os.Remove(path); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
