package model

type Todo struct {
	ID   string    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type TodoListResponse struct {
	Todos []Todo `json:"todos"`
}

type User struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type UserTodo struct {
	UserID string `json:"user_id"`
	TodoID string `json:"todo_id"`
}

type CreateTodoRequest struct {
	Text   string `json:"text" binding:"required"`
	UserID string `json:"user_id,omitempty"`
}

type UpdateTodoRequest struct {
	TodoID string `json:"todo_id"`
	Text   string `json:"text,omitempty"`
	Done   *bool  `json:"done,omitempty"`
}

type GetTodoRequest struct {
	UserID string `json:"user_id,omitempty"`
}

type LoginRequest struct {
	Email string `json:"email" binding:"required"`
}

type SignupRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
}

type AuthResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name,omitempty"`
}