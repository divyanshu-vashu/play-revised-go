package routes

import (
	"todo-exp/model"
	"todo-exp/service"
	"fmt"

	"github.com/gin-gonic/gin"
)

// http://localhost:8080/list-todos
func ListTodos(c *gin.Context) {
	var request model.GetTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	service := service.TodoService{}
	var userID *string
	if request.UserID != "" {
		userID = &request.UserID
	}
	todos, err := service.ListTodos(userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, todos)
}

func CreateTodo(c *gin.Context) {
	var request model.CreateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	service := service.TodoService{}
	fmt.Println("request is : ",request)
	createTodo, err := service.CreateTodo(request.Text, request.UserID)
	if err != nil {
		fmt.Println("Error creating todo in routes:", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, createTodo)
}

func UpdateTodo(c *gin.Context){
	var request model.UpdateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	
	service := service.TodoService{}
	var text *string
	if request.Text != "" {
		text = &request.Text
	}
	if err := service.UpdateTodo(request.TodoID, text, request.Done); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Todo updated successfully"})
}

func Login(c *gin.Context) {
	var request model.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	service := service.TodoService{}
	authResponse, err := service.Login(request.Email)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, authResponse)
}

func Signup(c *gin.Context) {
	var request model.SignupRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	service := service.TodoService{}
	authResponse, err := service.Signup(request.Name, request.Email)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, authResponse)
}
