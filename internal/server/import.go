package server

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/CMR0649/MSM/internal/mock"
)

type exportManifest struct {
	Name        string `json:"name"`
	Core        string `json:"core"`
	CoreVersion string `json:"coreVersion"`
	Version     string `json:"version"`
	Port        int    `json:"port"`
	MemoryMB    int    `json:"memoryMB"`
	Motd        string `json:"motd"`
	Launcher    string `json:"launcher"`
	JavaVersion string `json:"javaVersion"`
}

func (a *App) handleImportServer(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(512 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "import_failed", "上传文件无效")
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		writeErr(w, http.StatusBadRequest, "import_failed", "请选择导出的服务器 ZIP")
		return
	}
	src, err := files[0].Open()
	if err != nil {
		writeErr(w, http.StatusBadRequest, "import_failed", err.Error())
		return
	}
	tmp, err := os.CreateTemp("", "msm-import-*.zip")
	if err != nil {
		src.Close()
		writeErr(w, http.StatusInternalServerError, "import_failed", err.Error())
		return
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	_, copyErr := io.Copy(tmp, src)
	src.Close()
	closeErr := tmp.Close()
	if copyErr != nil || closeErr != nil {
		writeErr(w, http.StatusBadRequest, "import_failed", "无法读取上传文件")
		return
	}
	manifest, err := readImportManifest(tmpPath)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "import_failed", err.Error())
		return
	}
	name := strings.TrimSuffix(filepath.Base(files[0].Filename), filepath.Ext(files[0].Filename))
	name = strings.TrimSuffix(name, "-server")
	if strings.TrimSpace(manifest.Name) != "" {
		name = manifest.Name
	}
	if manifest.Version == "" {
		writeErr(w, http.StatusBadRequest, "import_failed", "压缩包缺少 MSM 服务器信息")
		return
	}
	rec, err := a.java.Recommend(r.Context(), manifest.Version)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "java_version_unknown", err.Error())
		return
	}
	if rec.Runtime == nil {
		writeErr(w, http.StatusBadRequest, "java_required", fmt.Sprintf("请先下载或启用 Java %d", rec.RequiredMajor))
		return
	}
	srv, err := a.store.ImportZip(tmpPath, mock.ImportMeta{
		Name: name, Core: manifest.Core, CoreVersion: manifest.CoreVersion,
		Version: manifest.Version, Port: manifest.Port, MemoryMB: manifest.MemoryMB,
		Motd: manifest.Motd, JavaPath: rec.Runtime.Path, JavaVersion: rec.Runtime.Version,
		Launcher: manifest.Launcher, AcceptEULA: true,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, "import_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, srv)
}

func readImportManifest(path string) (exportManifest, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return exportManifest{}, fmt.Errorf("不是有效的 ZIP：%w", err)
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if entry.Name != "msm-server.json" {
			continue
		}
		file, err := entry.Open()
		if err != nil {
			return exportManifest{}, err
		}
		defer file.Close()
		var manifest exportManifest
		if err := json.NewDecoder(file).Decode(&manifest); err != nil {
			return exportManifest{}, fmt.Errorf("服务器信息无效：%w", err)
		}
		return manifest, nil
	}
	return exportManifest{}, fmt.Errorf("压缩包缺少 MSM 服务器信息")
}
