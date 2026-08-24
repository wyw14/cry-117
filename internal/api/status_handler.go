package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-117/internal/model"
)

type rescueRequest struct {
	OperationID string `json:"operation_id"`
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	status := http.StatusOK
	if !s.monitor.Healthy() {
		status = http.StatusServiceUnavailable
	}
	writeJSON(writer, status, map[string]any{"status": http.StatusText(status), "session": requestSession(request)})
}

func (s *Server) lineStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"state": s.monitor.Snapshot(), "interlocks": s.monitor.InterlockFacts()})
}

func (s *Server) finishRescue(writer http.ResponseWriter, request *http.Request) {
	id := model.RescueID(chi.URLParam(request, "rescueID"))
	if err := s.rescue.Finish(id); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"rescue_id": id, "status": "finished"})
}

type maintenanceRequest struct {
	HoldSeconds int64 `json:"hold_seconds"`
}

func (s *Server) completeMaintenance(writer http.ResponseWriter, request *http.Request) {
	cabinID, err := model.NewCabinID(chi.URLParam(request, "cabinID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input maintenanceRequest
	if err := json.NewDecoder(io.LimitReader(request.Body, 1<<20)).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, fmt.Errorf("decode request: %w", err))
		return
	}
	updated, err := s.maintenance.Complete(cabinID, time.Duration(input.HoldSeconds)*time.Second)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

type inspectionRequest struct {
	Passed bool `json:"passed"`
}

func (s *Server) inspectCabin(writer http.ResponseWriter, request *http.Request) {
	cabinID, err := model.NewCabinID(chi.URLParam(request, "cabinID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input inspectionRequest
	if err := json.NewDecoder(io.LimitReader(request.Body, 1<<20)).Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, fmt.Errorf("decode request: %w", err))
		return
	}
	inspection, err := s.grip.InspectAndAuthorize(cabinID, input.Passed, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, inspection)
}

func (s *Server) listRescue(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"items": s.rescue.List()})
}

func (s *Server) startRescue(writer http.ResponseWriter, request *http.Request) {
	var input rescueRequest
	decoder := json.NewDecoder(io.LimitReader(request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(writer, http.StatusBadRequest, fmt.Errorf("decode request: %w", err))
		return
	}
	active, err := s.rescue.Start(model.OperationID(input.OperationID))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, active)
}

func (s *Server) events(writer http.ResponseWriter, request *http.Request) {
	session := s.feed.Open()
	defer s.feed.Close(session)
	writeJSON(writer, http.StatusOK, map[string]any{"items": s.feed.Poll(session, 100)})
}

func encodeJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(true)
	return encoder.Encode(value)
}
