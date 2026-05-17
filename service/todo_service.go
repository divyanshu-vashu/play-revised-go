
package service

import (
	"context"
	"fmt"
	"todo-exp/model"
	"todo-exp/database"
	"github.com/google/uuid"
	"strings"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"



	// "github.com/ClickHouse/clickhouse-go/v2"
)


// list-todos

type TodoService struct {
	name string
	status string
}

func (t *TodoService) ListTodos(userID *string) (*model.TodoListResponse, error) {
	fmt.Println("Listing todos")

	conn, err := database.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	var (
		rows driver.Rows
	)

	if userID != nil {
		rows, err = conn.Query(ctx, `
			SELECT id, text, done
			FROM todos
			WHERE id IN (
				SELECT todo_id
				FROM user_todo
				WHERE user_id = ?
			)
		`, *userID)
	} else {
		rows, err = conn.Query(ctx, `
			SELECT id, text, done
			FROM todos
		`)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to fetch todos: %v", err)
	}

	var todos []model.Todo

	for rows.Next() {
		var todo model.Todo

		if err := rows.Scan(
			&todo.ID,
			&todo.Text,
			&todo.Done,
		); err != nil {
			return nil, fmt.Errorf("failed to scan todo: %v", err)
		}

		todos = append(todos, todo)
	}

	return &model.TodoListResponse{
		Todos: todos,
	}, nil
}

func (t *TodoService) CreateTodo(text string, userID string) (*model.Todo, error) {
	// Connect to database
	conn, err := database.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()


	// Insert todo into database
	todoID := uuid.New().String()
	fmt.Println("Creating todo with ID:", todoID)
	if err := conn.Exec(ctx, `
		INSERT INTO todos (id, text, done) VALUES (?, ?, ?)
	`, todoID, text, false); err != nil {
		fmt.Println("Error inserting todo:", err)
		return nil, fmt.Errorf("failed to insert todo: %v", err)
	}
	fmt.Println("debug : user id is ",userID)
	if err := conn.Exec(ctx, `
		INSERT INTO user_todo (user_id, todo_id) VALUES (?, ?)
	`, userID, todoID); err != nil {
		fmt.Println("Error inserting todo:", err)
		return nil, fmt.Errorf("failed to insert todo: %v", err)
	}

	// Get the inserted todo (simplified - in production you'd get the actual ID)
	// For now, we'll return a simple response
	todo := &model.Todo{
		ID:   todoID,
		Text: text,
		Done: false,
	}

	fmt.Printf("Created todo: %+v\n", todo)
	return todo, nil
}

func (t *TodoService) UpdateTodo(todoID string, text *string, done *bool) error {
	conn, err := database.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect database: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	query := "ALTER TABLE todos UPDATE "
	args := []interface{}{}
	updates := []string{}

	if text != nil {
		updates = append(updates, "text = ?")
		args = append(args, *text)
	}

	if done != nil {
		updates = append(updates, "done = ?")
		args = append(args, *done)
	}

	if len(updates) == 0 {
		return fmt.Errorf("nothing to update")
	}

	query += strings.Join(updates, ", ")
	query += " WHERE id = ?"

	args = append(args, todoID)

	if err := conn.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to update todo: %v", err)
	}

	return nil
}

func (t *TodoService) Login(email string) (*model.AuthResponse, error) {
	conn, err := database.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	// Use the todo_db database
	if err := conn.Exec(ctx, "USE todo_db"); err != nil {
		return nil, fmt.Errorf("failed to use database: %v", err)
	}

	// Check if user exists
	rows, err := conn.Query(ctx, `
		SELECT user_id, name, email
		FROM users
		WHERE email = ?
	`, email)
	if err != nil {
		return nil, fmt.Errorf("failed to query user: %v", err)
	}
	defer rows.Close()

	if rows.Next() {
		var user model.User
		if err := rows.Scan(&user.UserID, &user.Name, &user.Email); err != nil {
			return nil, fmt.Errorf("failed to scan user: %v", err)
		}
		
		return &model.AuthResponse{
			UserID: user.UserID,
			Email:  user.Email,
			Name:   user.Name,
		}, nil
	}

	return nil, fmt.Errorf("user not found")
}

func (t *TodoService) Signup(name, email string) (*model.AuthResponse, error) {
	conn, err := database.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	// Use the todo_db database
	if err := conn.Exec(ctx, "USE todo_db"); err != nil {
		return nil, fmt.Errorf("failed to use database: %v", err)
	}

	// Check if user already exists
	var count uint64
	err = conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM users
		WHERE email = ?
	`, email).Scan(&count)
	
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %v", err)
	}
	
	if count > 0 {
		return nil, fmt.Errorf("user already exists")
	}

	// Create new user
	userID := uuid.New().String()
	if err := conn.Exec(ctx, `
		INSERT INTO users (user_id, name, email) VALUES (?, ?, ?)
	`, userID, name, email); err != nil {
		return nil, fmt.Errorf("failed to create user: %v", err)
	}

	return &model.AuthResponse{
		UserID: userID,
		Email:  email,
		Name:   name,
	}, nil
}
