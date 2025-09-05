package main

import (
	"aws-lambda-todo-api-go/db"
	"aws-lambda-todo-api-go/handlers"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	db.InitDynamoDB()
	lambda.Start(Handler)
}

func Handler(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	switch req.HTTPMethod {
	case http.MethodGet:
		return handlers.FetchTodo(req)
	case http.MethodPost:
		return handlers.CreateTodo(req)
	case http.MethodPut:
		return handlers.UpdateTodo(req)
	case http.MethodDelete:
		return handlers.DeleteTodo(req)
	default:
		return handlers.MethodNotAllowed()
	}
}
