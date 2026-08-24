package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/grip"
	"github.com/wyw14/cry-117/internal/monitor"
	"github.com/wyw14/cry-117/internal/operation"
	"github.com/wyw14/cry-117/internal/rescue"
)

type Server struct {
	router      chi.Router
	operations  *operation.Coordinator
	monitor     *monitor.StateService
	feed        *monitor.EventFeed
	rescue      *rescue.Coordinator
	maintenance *cabin.MaintenanceService
	grip        *grip.Service
}

func NewServer(operations *operation.Coordinator, state *monitor.StateService, feed *monitor.EventFeed, rescueCoordinator *rescue.Coordinator, maintenance *cabin.MaintenanceService, gripService *grip.Service) *Server {
	server := &Server{operations: operations, monitor: state, feed: feed, rescue: rescueCoordinator, maintenance: maintenance, grip: gripService}
	router := chi.NewRouter()
	router.Use(server.requestContext)
	router.Get("/healthz", server.health)
	router.Route("/api", func(r chi.Router) {
		r.Get("/operations", server.listOperations)
		r.Post("/operations", server.createOperation)
		r.Post("/operations/{operationID}/board", server.boardOperation)
		r.Post("/operations/{operationID}/depart", server.departOperation)
		r.Get("/line-status", server.lineStatus)
		r.Get("/rescue", server.listRescue)
		r.Post("/rescue", server.startRescue)
		r.Delete("/rescue/{rescueID}", server.finishRescue)
		r.Post("/cabins/{cabinID}/maintenance", server.completeMaintenance)
		r.Post("/cabins/{cabinID}/inspection", server.inspectCabin)
		r.Get("/events", server.events)
	})
	server.router = router
	return server
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) HTTP(address string) *http.Server {
	return &http.Server{Addr: address, Handler: s.router, ReadHeaderTimeout: 5 * time.Second}
}
