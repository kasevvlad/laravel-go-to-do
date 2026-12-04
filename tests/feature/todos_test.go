package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheHomePageRedirectsToTodos(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/todos")
}

func TestTodosAreListedWithOpenOnesFirst(t *testing.T) {
	client := tests.New(t)
	done := client.Create(factories.Todo.State(factories.Completed))
	open := client.Create(factories.Todo)

	client.Get("/todos").
		AssertOK().
		AssertInertia("Todos/Index").
		AssertProp("todos.0.title", open.Title).
		AssertProp("todos.1.title", done.Title)
}

func TestATodoCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"Buy milk"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "Buy milk", "completed": false})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {""}}).AssertInvalid("title")

	client.AssertDatabaseEmpty("todos")
}

func TestATodoCanBeCompleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Patch(fmt.Sprintf("/todos/%d", todo.ID), url.Values{"completed": {"1"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": todo.Title, "completed": true})
}

func TestATodoCanBeRenamed(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Patch(fmt.Sprintf("/todos/%d", todo.ID), url.Values{"title": {"Walk the dog"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "Walk the dog", "completed": false})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Delete(fmt.Sprintf("/todos/%d", todo.ID)).AssertRedirect("/todos")

	client.AssertModelMissing(&todo)
}

func TestUpdatingAMissingTodoIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Patch("/todos/999999", url.Values{"completed": {"1"}}).AssertNotFound()
}
