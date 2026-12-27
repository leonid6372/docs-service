package http

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/http/handlers"
	"github.com/leonid6372/docs-service/internal/http/middlewares"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/pkg/errs"
)

type Server struct {
	ctx  context.Context
	echo *echo.Echo
	addr string
}

func NewServer(parentCtx context.Context, addr string, sessionsService *sessions.Service, h *handlers.Handlers) *Server {
	// ignore cancel context, because echo will cancel it on shutdown
	ctx := context.WithoutCancel(parentCtx)

	e := echo.New()

	e.Validator = new(requests.Validator)

	e.Add(http.MethodPost, "/api/register", h.Register)
	e.Add(http.MethodPost, "/api/auth", h.Login)

	authRoutes := e.Group("/api")
	authRoutes.Use(middlewares.Auth(sessionsService))

	authRoutes.Add(http.MethodPost, "/docs", h.CreateDocument)
	authRoutes.Add(http.MethodGet, "/docs/:id", h.GetDocumentByID)
	authRoutes.Add(http.MethodHead, "/docs/:id", h.GetDocumentMetaByID)

	authRoutes.Add(http.MethodGet, "/docs", h.GetDocumentsList)
	authRoutes.Add(http.MethodHead, "/docs", h.GetDocumentsListMeta)

	authRoutes.Add(http.MethodDelete, "/docs/:id", h.DeleteDocumentByID)

	authRoutes.Add(http.MethodPost, "/auth/:token", h.Logout)

	return &Server{
		ctx:  ctx,
		echo: e,
		addr: addr,
	}
}

func (s *Server) Start() error {
	s.echo.Server.BaseContext = func(_ net.Listener) context.Context { return s.ctx }

	err := s.echo.Start(s.addr)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return errs.NewStack(err)
	}

	return nil
}

func (s *Server) Stop() error {
	err := s.echo.Shutdown(s.ctx)
	if err != nil {
		return errs.NewStack(err)
	}

	return nil
}
