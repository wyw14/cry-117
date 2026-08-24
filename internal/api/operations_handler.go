package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/operation"
)

type operationRequest struct {
	CabinID   string `json:"cabin_id"`
	StationID string `json:"station_id"`
	AttemptID string `json:"attempt_id"`
}

func (s *Server) listOperations(writer http.ResponseWriter, request *http.Request) {
	operations := s.operations.Operations()
	writeJSON(writer, http.StatusOK, map[string]any{"items": operations, "summary": operation.Summarize(operations)})
}

func (s *Server) createOperation(writer http.ResponseWriter, request *http.Request) {
	input, err := decodeOperationRequest(request.Body)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cabinID, err := model.NewCabinID(input.CabinID)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	stationID, err := model.NewStationID(input.StationID)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	created, err := s.operations.Plan(cabinID, stationID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (s *Server) boardOperation(writer http.ResponseWriter, request *http.Request) {
	id := model.OperationID(chi.URLParam(request, "operationID"))
	result, err := s.operations.BeginBoarding(id)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) departOperation(writer http.ResponseWriter, request *http.Request) {
	id := model.OperationID(chi.URLParam(request, "operationID"))
	input, err := decodeOperationRequest(request.Body)
	if err != nil && err != io.EOF {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	attemptID := input.AttemptID
	if attemptID == "" {
		attemptID = string(requestSession(request))
	}
	result, current, err := s.operations.Depart(id, attemptID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"departure": result, "operation": current})
}

func decodeOperationRequest(reader io.Reader) (operationRequest, error) {
	var input operationRequest
	decoder := json.NewDecoder(io.LimitReader(reader, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return operationRequest{}, fmt.Errorf("decode request: %w", err)
	}
	return input, nil
}
