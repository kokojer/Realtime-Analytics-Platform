package apihttp

import (
	"encoding/json"
	"net/http"
	"strconv"
)

var allowedQueryParams = map[string]map[string]struct{}{
	"GET /api/analytics/summary": {
		"period": {}, "from": {}, "to": {}, "event_source": {}, "event_name": {}, "event_type": {},
	},
	"GET /api/analytics/events-series": {
		"period": {}, "from": {}, "to": {}, "event_source": {}, "event_name": {}, "event_type": {},
	},
	"GET /api/analytics/latest-events": {
		"period": {}, "from": {}, "to": {}, "event_source": {}, "event_name": {}, "event_type": {}, "limit": {}, "cursor": {},
	},
	"GET /api/analytics/dimensions": {
		"period": {}, "from": {}, "to": {}, "event_source": {}, "event_name": {}, "event_type": {},
	},
	"GET /api/api-keys": {
		"limit": {}, "offset": {},
	},
}

func validateQueryParams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		if allowed, ok := allowedQueryParams[request.Method+" "+request.URL.Path]; ok {
			for name := range request.URL.Query() {
				if _, ok := allowed[name]; !ok {
					writeBadRequest(responseWriter, "unknown query parameter: "+name)
					return
				}
			}
		}
		if !validateIntegerQuery(responseWriter, request, "limit") {
			return
		}
		if !validateIntegerQuery(responseWriter, request, "offset") {
			return
		}

		if request.Method != http.MethodGet || !isAnalyticsPath(request.URL.Path) {
			next.ServeHTTP(responseWriter, request)
			return
		}

		query := request.URL.Query()
		if values, ok := query["period"]; ok {
			for _, value := range values {
				if value == "" {
					writeBadRequest(responseWriter, "period must be 1h, 24h, or 7d")
					return
				}
			}
		}
		if values, ok := query["event_type"]; ok {
			for _, value := range values {
				if value == "" {
					writeBadRequest(responseWriter, "event_type must be accepted or error")
					return
				}
			}
		}

		next.ServeHTTP(responseWriter, request)
	})
}

func validateIntegerQuery(responseWriter http.ResponseWriter, request *http.Request, name string) bool {
	values, ok := request.URL.Query()[name]
	if !ok {
		return true
	}
	if len(values) != 1 {
		writeBadRequest(responseWriter, name+" must be a single integer")
		return false
	}
	if _, err := strconv.Atoi(values[0]); err != nil {
		writeBadRequest(responseWriter, name+" must be an integer")
		return false
	}

	return true
}

func isAnalyticsPath(path string) bool {
	switch path {
	case "/api/analytics/summary",
		"/api/analytics/events-series",
		"/api/analytics/latest-events",
		"/api/analytics/dimensions":
		return true
	default:
		return false
	}
}

func writeBadRequest(responseWriter http.ResponseWriter, detail string) {
	responseWriter.Header().Set("Content-Type", "application/problem+json")
	responseWriter.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(responseWriter).Encode(map[string]any{
		"title":  "Bad Request",
		"status": http.StatusBadRequest,
		"detail": detail,
	})
}
