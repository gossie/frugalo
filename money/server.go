package money

import (
	"embed"
	"fmt"
	"net/http"
)

type Server struct {
	assets, htmlTemplates embed.FS
	basePath              string
}

func NewServer(assets, htmlTemplates embed.FS, basePath string) *Server {
	s := Server{
		assets:        assets,
		htmlTemplates: htmlTemplates,
		basePath:      basePath,
	}

	s.routes()

	return &s
}

func (s *Server) ServeHTTP(port string) {
	http.ListenAndServe(fmt.Sprintf(":%v", port), nil)
}
