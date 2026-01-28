package customerrors

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type ErrorResponse struct {
	Success bool          `json:"success"`
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"`
}

func Write(w http.ResponseWriter, err error) {
	if err == nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Success: false,
			Code:    "UnknownError",
			Message: "An unknown error occurred",
		})
		return
	}
	lang := "fa-ir"

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// اگر خطای ent not found بود
	if strings.Contains(err.Error(), "record not found") {
		err = NotFound.New()
	} else if strings.Contains(err.Error(), "duplicate key value violates unique constrain") {
		err = AlreadyExists.New()
	}

	var ce *CustomError
	if errors.As(err, &ce) {
		msg := ce.Message(lang)
		if msg == "" {
			ce = &InternalError
			msg = ce.Message(lang)
		}

		writeJSON(w, ce.HTTPStatus(), ErrorResponse{
			Success: false,
			Code:    ce.Code(),
			Message: msg,
			Details: mapDetails(ce.Details()),
		})
		return
	}

	// fallback
	ce = &InternalError
	writeJSON(w, ce.HTTPStatus(), ErrorResponse{
		Success: false,
		Code:    ce.Code(),
		Message: ce.Message(lang),
	})
}

func mapDetails(list []ErrorDetails) []ErrorDetail {
	out := make([]ErrorDetail, len(list))
	for i, d := range list {
		out[i] = ErrorDetail{
			Field:   d.Field(),
			Code:    d.Code(),
			Message: d.Message(),
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	b, _ := json.Marshal(body)
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
