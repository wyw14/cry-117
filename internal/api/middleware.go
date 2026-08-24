package api

import (
	"context"
	"net/http"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type requestKey string

const requestSessionKey requestKey = "request-session"

func (s *Server) requestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		sessionID := model.NewSessionID()
		ctx := context.WithValue(request.Context(), requestSessionKey, sessionID)
		writer.Header().Set("X-CableRide-Session", string(sessionID))
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func requestSession(request *http.Request) model.SessionID {
	value, _ := request.Context().Value(requestSessionKey).(model.SessionID)
	return value
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	encoder := jsonEncoder{writer: writer}
	if err := encoder.Encode(value); err != nil {
		return
	}
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]any{"error": err.Error(), "time": time.Now().UTC()})
}

type jsonEncoder struct {
	writer http.ResponseWriter
}

func (e jsonEncoder) Encode(value any) error {
	return encodeJSON(e.writer, value)
}
