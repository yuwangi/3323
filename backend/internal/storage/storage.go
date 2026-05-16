package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	"udp-recorder/internal/config"
)

type FileInfo struct {
	Path       string
	Handle     *os.File
	Size       int64
	LastActive time.Time
}

type StorageManager struct {
	mu          sync.Mutex
	SessionDir  string
	IPFiles     map[string]*FileInfo
	LRU         []string
	MaxIPCount  int
	MaxFileSize int64
	Prefix      string
}

func NewStorageManager() (*StorageManager, error) {
	cfg := config.GetConfig()
	sessionName := fmt.Sprintf("%s_%s", cfg.FilePrefix, time.Now().Format("20060102_150405"))
	sessionDir := filepath.Join(cfg.StorageDir, sessionName)

	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		return nil, err
	}

	return &StorageManager{
		SessionDir:  sessionDir,
		IPFiles:     make(map[string]*FileInfo),
		LRU:         make([]string, 0),
		MaxIPCount:  cfg.MaxIPCount,
		MaxFileSize: int64(cfg.MaxFileSizeMB) * 1024 * 1024,
		Prefix:      cfg.FilePrefix,
	}, nil
}

func (sm *StorageManager) Write(ip string, data []byte) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	fi, exists := sm.IPFiles[ip]
	if !exists {
		// LRU Check
		if len(sm.LRU) >= sm.MaxIPCount {
			sm.removeOldest()
		}

		var err error
		fi, err = sm.createNewFile(ip)
		if err != nil {
			return err
		}
		sm.IPFiles[ip] = fi
		sm.LRU = append(sm.LRU, ip)
	} else {
		// Update LRU: move ip to the end
		sm.updateLRU(ip)

		// Check File Size
		if fi.Size+int64(len(data)) > sm.MaxFileSize {
			fi.Handle.Close()
			var err error
			fi, err = sm.createNewFile(ip)
			if err != nil {
				return err
			}
			sm.IPFiles[ip] = fi
		}
	}

	n, err := fi.Handle.Write(data)
	if err != nil {
		return err
	}
	fi.Size += int64(n)
	fi.LastActive = time.Now()

	return nil
}

func (sm *StorageManager) createNewFile(ip string) (*FileInfo, error) {
	safeIP := fmt.Sprintf("%s_%d", ip, time.Now().UnixNano())
	fileName := fmt.Sprintf("%s_%s.bin", sm.Prefix, safeIP)
	path := filepath.Join(sm.SessionDir, fileName)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Path:   path,
		Handle: f,
		Size:   0,
	}, nil
}

func (sm *StorageManager) updateLRU(ip string) {
	for i, v := range sm.LRU {
		if v == ip {
			sm.LRU = append(sm.LRU[:i], sm.LRU[i+1:]...)
			sm.LRU = append(sm.LRU, ip)
			break
		}
	}
}

func (sm *StorageManager) removeOldest() {
	if len(sm.LRU) == 0 {
		return
	}
	oldest := sm.LRU[0]
	sm.LRU = sm.LRU[1:]

	if fi, ok := sm.IPFiles[oldest]; ok {
		fi.Handle.Close()
		delete(sm.IPFiles, oldest)
	}
}

func (sm *StorageManager) Close() {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	for _, fi := range sm.IPFiles {
		fi.Handle.Close()
	}
}
