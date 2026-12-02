package money

import (
	"fmt"
	"html/template"
	"net/http"
)

var templates *template.Template

func renderTemplate(w http.ResponseWriter, tmpl string, data any) {
	err := templates.ExecuteTemplate(w, fmt.Sprintf("%s.html", tmpl), data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) routes() {
	pathFunc := func(path string) string {
		return s.basePath + path
	}

	templates = template.Must(template.New("").Funcs(template.FuncMap{
		"path": pathFunc,
	}).ParseFS(s.htmlTemplates, "templates/scaffold.html", "templates/index.html"))

	http.Handle("GET /assets/{dir}/{file}", http.FileServer(http.FS(s.assets)))
	http.HandleFunc("GET /", s.indexHandler())
}

func (s *Server) indexHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "index", nil)
	}
}
