package routes

import (
	"net/http"

	"uploadsystem/handlers"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// File upload routes
	mux.HandleFunc("/upload", handlers.UploadFileHandler)
	mux.HandleFunc("/files", handlers.ListFilesHandler)
	mux.HandleFunc("/files/", handlers.DownloadFileHandler)

	return mux
}
