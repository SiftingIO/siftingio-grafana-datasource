package plugin

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/models"
)

// apiError wraps a non-2xx response from the Sifting IO API with a message that
// is safe and useful to show in a Grafana panel. It records the HTTP status and
// whether Grafana should blame the data source (downstream) or the plugin.
type apiError struct {
	status  int
	source  backend.ErrorSource
	message string
}

func (e *apiError) Error() string { return e.message }

// newAPIError turns a raw status code and decoded error body into a friendly
// apiError. The wording is aimed at a dashboard user, not a developer reading
// logs, so it explains what to do rather than echoing the machine code.
func newAPIError(status int, body models.APIError) *apiError {
	source := backend.ErrorSourceDownstream
	var message string

	switch status {
	case http.StatusUnauthorized:
		message = "Invalid or missing Sifting IO API key. Check the key on the data source settings page."
	case http.StatusForbidden:
		message = "Your Sifting IO subscription does not include this market or data product."
	case http.StatusNotFound:
		message = firstNonEmpty(body.Message, "The requested symbol or resource was not found.")
	case http.StatusNotAcceptable:
		// The client always negotiates gzip, so a 406 means something stripped
		// the Accept-Encoding header in transit. That is on us, not the user.
		source = backend.ErrorSourcePlugin
		message = "The API rejected the request for not requesting gzip. This is a plugin bug — please report it."
	case http.StatusUnprocessableEntity:
		if body.Earliest != "" {
			message = fmt.Sprintf("No data is available before %s. Narrow the dashboard time range and try again.", body.Earliest)
		} else {
			message = firstNonEmpty(body.Message, "No data is available for the requested window.")
		}
	case http.StatusTooManyRequests:
		message = "Hit the Sifting IO rate limit. Try a longer interval or a smaller time range."
	case http.StatusServiceUnavailable:
		message = "Sifting IO is temporarily unavailable. Please try again shortly."
	default:
		message = firstNonEmpty(body.Message, body.Error, fmt.Sprintf("Sifting IO returned an unexpected status %d.", status))
	}

	return &apiError{status: status, source: source, message: message}
}

// errorResponse converts any error returned while serving a query into a
// DataResponse with the right status and error source so Grafana renders it
// sensibly (and so alerting attributes failures correctly).
func errorResponse(err error) backend.DataResponse {
	var ae *apiError
	if errors.As(err, &ae) {
		status := backend.Status(ae.status)
		if status == 0 {
			status = backend.StatusUnknown
		}
		return backend.ErrDataResponseWithSource(status, ae.source, ae.message)
	}
	// Anything else is a transport/decoding problem talking to the upstream API.
	return backend.ErrDataResponseWithSource(backend.StatusInternal, backend.ErrorSourceDownstream, err.Error())
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
