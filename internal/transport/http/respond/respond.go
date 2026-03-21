package respond

import (
	"encoding/json"
	"errors"
	"net/http"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if payload == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(payload)
}

func Error(w http.ResponseWriter, err error) {
	var apiErr *apierror.Error
	if errors.As(err, &apiErr) {
		JSON(w, apiErr.Status, dto.ErrorResponse{
			Error: dto.ErrorBody{
				Code:    string(apiErr.Code),
				Message: apiErr.Message,
			},
		})
		return
	}

	JSON(w, http.StatusInternalServerError, dto.InternalErrorResponse{
		Error: dto.ErrorBody{
			Code:    string(apierror.CodeInternalError),
			Message: "internal server error",
		},
	})
}
