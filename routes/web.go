package routes

import (
	"net/http"
	"uploadfile/handlers"
)

func RegisterRoutes() {
	http.HandleFunc("/uploadfile", handlers.UploadFile)

	http.ListenAndServe(":8082", nil)
}
