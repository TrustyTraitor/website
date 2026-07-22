package api

import (
	"context"
	"log"
	"net/http"

	"github.com/trustytraitor/website/web/templates"
	"github.com/trustytraitor/website/web/templates/blog"
	"github.com/trustytraitor/website/web/templates/projects"
)

var Links = []templates.NavItem{
	{
		Name: "Home",
		Path: "/home/",
	},
	{
		Name: "Blog",
		Path: "/blog/",
	},
	{
		Name: "Projects",
		Path: "/projects/",
	},
}

var my_ctx Context

func root_handler(w http.ResponseWriter, req *http.Request) {
	templates.Index("Michael Gain", templates.Home()).Render(my_ctx, w)
}

func blog_handler(w http.ResponseWriter, req *http.Request) {
	templates.Index("Michael Gain", blog.Blog()).Render(my_ctx, w)
}

func projects_handler(w http.ResponseWriter, req *http.Request) {
	templates.Index("Michael Gain", projects.Projects()).Render(my_ctx, w)
}

func Start() {
	my_ctx = Context{context.Background()}
	my_ctx.AddValue("Links", Links)

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./build/static/"))))
	mux.HandleFunc("/blog/", blog_handler)
	mux.HandleFunc("/projects/", projects_handler)
	mux.HandleFunc("/", root_handler)
	log.Fatal(http.ListenAndServe(":3000", mux))
}
