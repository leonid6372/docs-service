package http

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"

	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/http/handlers"
	"github.com/leonid6372/docs-service/internal/http/middlewares"
	"github.com/leonid6372/docs-service/internal/http/requests"
	_ "github.com/leonid6372/docs-service/internal/http/swagger"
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
	e.HideBanner = true
	e.Validator = new(requests.Validator)

	e.Use(middlewares.NotImplemented())

	apiRoutes := e.Group("/api")

	apiRoutes.GET("/swagger", func(c echo.Context) error {
		return c.Redirect(http.StatusFound, "/api/swagger/index.html")
	})
	apiRoutes.GET("/swagger/*", echoSwagger.WrapHandler)

	apiRoutes.Add(http.MethodPost, "/register", h.Register)
	apiRoutes.Add(http.MethodPost, "/auth", h.Login)
	apiRoutes.Add(http.MethodPost, "/auth/:token", h.Logout)
	apiRoutes.Any("/auth/:token/*", h.NotImplemented)

	authMW := middlewares.AuthMW(sessionsService)

	apiRoutes.Add(http.MethodPost, "/docs", h.CreateDocument)
	apiRoutes.Add(http.MethodGet, "/docs", h.GetDocumentsList, authMW)
	apiRoutes.Add(http.MethodHead, "/docs", h.GetDocumentsList, authMW)

	apiRoutes.Add(http.MethodGet, "/docs/:id", h.GetDocumentByID, authMW)
	apiRoutes.Add(http.MethodHead, "/docs/:id", h.GetDocumentByID, authMW)
	apiRoutes.Add(http.MethodDelete, "/docs/:id", h.DeleteDocumentByID, authMW)
	apiRoutes.Any("/docs/:id/*", h.NotImplemented)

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
