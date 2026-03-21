package respond

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
)

func DecodeJSON(r *http.Request, out any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return apierror.InvalidRequest("request body is required")
		}
		return apierror.InvalidRequest("invalid JSON body")
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return apierror.InvalidRequest("request body must contain a single JSON object")
	}

	return nil
}
