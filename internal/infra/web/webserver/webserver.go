package webserver

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type HandlerConfig struct {
	Path    string
	Method  string
	Handler http.HandlerFunc
}

type WebServer struct {
	Router        chi.Router
	Handlers      map[string]http.HandlerFunc
	HandlerList   []HandlerConfig
	WebServerPort string
}

func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		Handlers:      make(map[string]http.HandlerFunc),
		HandlerList:   []HandlerConfig{},
		WebServerPort: serverPort,
	}
}

func (s *WebServer) AddHandler(path string, handler http.HandlerFunc) {
	s.Handlers[path] = handler
}

func (s *WebServer) AddHandlerWithMethod(path string, method string, handler http.HandlerFunc) {
	s.HandlerList = append(s.HandlerList, HandlerConfig{
		Path:    path,
		Method:  method,
		Handler: handler,
	})
}

func (s *WebServer) Start() {
	s.Router.Use(middleware.Logger)
	for path, handler := range s.Handlers {
		s.Router.Handle(path, handler)
	}
	for _, h := range s.HandlerList {
		switch h.Method {
		case "GET":
			s.Router.Get(h.Path, h.Handler)
		case "POST":
			s.Router.Post(h.Path, h.Handler)
		case "PUT":
			s.Router.Put(h.Path, h.Handler)
		case "DELETE":
			s.Router.Delete(h.Path, h.Handler)
		default:
			s.Router.Handle(h.Path, h.Handler)
		}
	}
	addr := s.WebServerPort
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}
	log.Printf("WebServer: Tentando iniciar em %s", addr)
	if err := http.ListenAndServe(addr, s.Router); err != nil {
		log.Printf("WebServer: Erro ao iniciar: %v", err)
		panic(fmt.Sprintf("WebServer falhou ao iniciar: %v", err))
	}
}
