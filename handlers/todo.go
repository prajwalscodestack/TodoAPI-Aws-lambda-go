package handlers

import (
	"aws-lambda-todo-api-go/db"
	"aws-lambda-todo-api-go/models"
	"encoding/json"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
)

func FetchTodo(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	id := req.QueryStringParameters["id"]
	if id == "" {
		return APIReponse(http.StatusNotFound, ErrorPayload{
			ErrorMsg: "Route not found",
		})
	}
	result, err := db.GetTodo(id)
	if err != nil {
		log.Println("Error while fetching todo:", err.Error())
		return APIReponse(http.StatusInternalServerError, ErrorPayload{
			ErrorMsg: "failed to fetch todo!",
		})
	}
	return APIReponse(http.StatusOK, result)
}

func CreateTodo(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	var todo models.Todo
	if err := json.Unmarshal([]byte(req.Body), &todo); err != nil {
		return APIReponse(http.StatusBadRequest, ErrorPayload{
			ErrorMsg: "Invalid request body",
		})
	}
	if todo.ID == "" {
		todo.ID = uuid.New().String()
	}

	err := db.InsertTodo(todo)
	if err != nil {
		log.Println("Error while inserting todo:", err.Error())
		return APIReponse(http.StatusInternalServerError, ErrorPayload{ErrorMsg: "Failed to create todo"})
	}
	return APIReponse(http.StatusOK, todo)
}
func UpdateTodo(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	id := req.QueryStringParameters["id"]
	var todo models.Todo
	if err := json.Unmarshal([]byte(req.Body), &todo); err != nil {
		return APIReponse(http.StatusBadRequest, ErrorPayload{
			ErrorMsg: "Invalid request body",
		})
	}
	todo.ID = id // Keep ID consistent
	if err := db.UpdateTodo(todo); err != nil {
		log.Println("Error while updating todo:", err.Error())
		return APIReponse(http.StatusInternalServerError, ErrorPayload{ErrorMsg: "Failed to updating todo!"})
	}
	return APIReponse(http.StatusOK, todo)
}
func DeleteTodo(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	id := req.QueryStringParameters["id"]
	if id == "" {
		return APIReponse(http.StatusNotFound, ErrorPayload{
			ErrorMsg: "Route not found",
		})
	}
	err := db.DeleteTodo(id)
	if err != nil {
		log.Println("Error while deleting todo:", err.Error())
		return APIReponse(http.StatusInternalServerError, ErrorPayload{ErrorMsg: "Failed to delete todo"})
	}
	return APIReponse(http.StatusOK, "Successfully delete todo!")
}

func MethodNotAllowed() (*events.APIGatewayProxyResponse, error) {
	return APIReponse(http.StatusMethodNotAllowed, "Method not allowed")
}
