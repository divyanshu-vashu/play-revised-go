package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"todo-exp/database"
	"todo-exp/routes"
)


func main() {
	fmt.Println("Hello Todo App")
	if err := database.InitSetup(); err != nil {
        log.Fatal("Failed to initialize database:", err)
    }
	router := gin.Default()
	router.StaticFS("/static", http.Dir("static"))
	router.StaticFile("/", "static/index.html")
	router.POST("/list-todos", routes.ListTodos)
	router.POST("/create-todo", routes.CreateTodo)
	router.PUT("/update-todo",routes.UpdateTodo)
	router.POST("/login", routes.Login)
	router.POST("/signup", routes.Signup)
	router.Run(":8080")
}

