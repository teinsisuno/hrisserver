// Package httpx adalah satu-satunya tempat bentuk respons JSON ditentukan.
package httpx

import (
	"encoding/json"
	"log"
	"net/http"
)

type H map[string]any

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(payload); err != nil {
		log.Printf("httpx: encode: %v", err)
	}
}

// Data membalas {"data": ...}.
func Data(w http.ResponseWriter, payload any) {
	JSON(w, http.StatusOK, H{"data": payload})
}

// Page membalas daftar beserta meta paginasi.
func Page(w http.ResponseWriter, items any, meta H) {
	JSON(w, http.StatusOK, H{"data": items, "meta": meta})
}

// Created membalas 201 dengan objek yang baru dibuat.
func Created(w http.ResponseWriter, payload any) {
	JSON(w, http.StatusCreated, H{"data": payload})
}

// OK membalas 200 dengan pesan singkat.
func OK(w http.ResponseWriter, message string) {
	JSON(w, http.StatusOK, H{"message": message})
}

// Error membalas {"error":{"code","message"}}.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, H{"error": H{"code": code, "message": message}})
}

// FieldError membalas 422 beserta peta field → pesan.
func FieldError(w http.ResponseWriter, fields map[string]string) {
	message := "Data yang dikirim belum lengkap atau tidak valid."
	for _, value := range fields {
		if value != "" {
			message = value
			break
		}
	}
	JSON(w, http.StatusUnprocessableEntity, H{
		"error": H{"code": "validation_error", "message": message, "fields": fields},
	})
}

// Forbidden membalas 403 dan menyebut resource/bit yang kurang agar mudah
// didiagnosis dari log maupun DevTools.
func Forbidden(w http.ResponseWriter, resource, action string) {
	detail := H{"code": "forbidden", "message": "Anda tidak memiliki izin untuk aksi ini."}
	if resource != "" {
		detail["resource"] = resource
	}
	if action != "" {
		detail["bit"] = action
	}
	JSON(w, http.StatusForbidden, H{"error": detail})
}

// NotFound membalas 404 standar.
func NotFound(w http.ResponseWriter, message string) {
	Error(w, http.StatusNotFound, "not_found", message)
}
