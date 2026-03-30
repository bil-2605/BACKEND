package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const uploadDir = "./uploads"
const maxFileSize = 10 << 20 // 10 MB

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type FileInfo struct {
	FileName  string `json:"file_name"`
	Size      int64  `json:"size"`
	URL       string `json:"url"`
	UploadedAt string `json:"uploaded_at"`
}

// UploadFileHandler handles POST /upload
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed. Use POST.",
		})
		return
	}

	// Limit request body size
	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)

	// Parse multipart form
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "File too large or invalid form. Max size is 10MB.",
		})
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Failed to read file from form. Use field name 'file'.",
		})
		return
	}
	defer file.Close()

	// Validate file extension
	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true,
		".gif": true, ".pdf": true, ".txt": true,
		".zip": true, ".docx": true, ".xlsx": true,
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedExts[ext] {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: fmt.Sprintf("File type '%s' is not allowed.", ext),
		})
		return
	}

	// Create uploads directory if it doesn't exist
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Failed to create upload directory.",
		})
		return
	}

	// Generate unique filename
	timestamp := time.Now().UnixNano()
	safeFilename := fmt.Sprintf("%d_%s", timestamp, filepath.Base(fileHeader.Filename))
	destPath := filepath.Join(uploadDir, safeFilename)

	// Save file to disk
	dst, err := os.Create(destPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Failed to save file.",
		})
		return
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Failed to write file content.",
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "File uploaded successfully.",
		Data: FileInfo{
			FileName:   safeFilename,
			Size:       size,
			URL:        fmt.Sprintf("/files/%s", safeFilename),
			UploadedAt: time.Now().Format(time.RFC3339),
		},
	})
}

// ListFilesHandler handles GET /files
func ListFilesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed. Use GET.",
		})
		return
	}

	// Ensure uploads directory exists
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Failed to access upload directory.",
		})
		return
	}

	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "Failed to list files.",
		})
		return
	}

	var files []FileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, FileInfo{
			FileName:   entry.Name(),
			Size:       info.Size(),
			URL:        fmt.Sprintf("/files/%s", entry.Name()),
			UploadedAt: info.ModTime().Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: fmt.Sprintf("Found %d file(s).", len(files)),
		Data:    files,
	})
}

// DownloadFileHandler handles GET /files/{filename}
func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed. Use GET.",
		})
		return
	}

	// Extract filename from URL path
	filename := strings.TrimPrefix(r.URL.Path, "/files/")
	if filename == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Filename is required.",
		})
		return
	}

	// Prevent directory traversal
	filename = filepath.Base(filename)
	filePath := filepath.Join(uploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "File not found.",
		})
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	http.ServeFile(w, r, filePath)
}

// writeJSON sends a JSON response
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
