package api

import (
	"log/slog"
	"net/url"

	"github.com/go-chi/chi/v5"
)

type Routable interface {
	BasePath() (string, error)
	GetName() string
	Router() *chi.Mux
}

type BaseController struct {
	logger *slog.Logger
	ApiVer string
	prefix string
	name   string
}

func NewBaseController(logger *slog.Logger, apiVer string, prefix string, name string) *BaseController {
	return &BaseController{
		logger: logger,
		ApiVer: apiVer,
		prefix: prefix,
		name:   name,
	}
}

func (c *BaseController) BasePath() (string, error) {
	path, err := url.JoinPath("/", "api", c.ApiVer, c.prefix)
	return path, err
}

func (c *BaseController) Router() *chi.Mux {
	panic("Not implemented")
}

func (c *BaseController) GetName() string {
	return c.name
}
