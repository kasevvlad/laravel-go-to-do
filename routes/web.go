package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/todos"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/todos")

	route.Resource("todos", routing.Resource{
		Index:   todos.Index,
		Store:   todos.Store,
		Update:  todos.Update,
		Destroy: todos.Destroy,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
