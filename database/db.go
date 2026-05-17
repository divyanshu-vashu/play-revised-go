package database

import (
    "context"
    "fmt"

    "github.com/ClickHouse/clickhouse-go/v2"
    "github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)


// create db if not exist
func InitSetup() error {
    conn, err := Connect()
    if err != nil {
        return fmt.Errorf("failed to connect: %v", err)
    }
    defer conn.Close()

    ctx := context.Background()

    // Create database if not exists
    if err := conn.Exec(ctx, "CREATE DATABASE IF NOT EXISTS todo_db"); err != nil {
        return fmt.Errorf("failed to create database: %v", err)
    }

    // Use the database
    if err := conn.Exec(ctx, "USE todo_db"); err != nil {
        return fmt.Errorf("failed to use database: %v", err)
    }

    // Create todos table
    if err := conn.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS todos (
            id String,
            text String,
            done Bool DEFAULT False,
            created_at DateTime DEFAULT now()
        ) ENGINE = MergeTree()
        ORDER BY id
    `); err != nil {
        return fmt.Errorf("failed to create todos table: %v", err)
    }

    // Create users table
    if err := conn.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS users (
            user_id String,
            name String,
            email String,
            created_at DateTime DEFAULT now()
        ) ENGINE = MergeTree()
        ORDER BY user_id
    `); err != nil {
        return fmt.Errorf("failed to create users table: %v", err)
    }

    // Create user_todo junction table
    if err := conn.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS user_todo (
            user_id String,
            todo_id String,
            created_at DateTime DEFAULT now()
        ) ENGINE = MergeTree()
        ORDER BY (user_id, todo_id)
    `); err != nil {
        return fmt.Errorf("failed to create user_todo table: %v", err)
    }

    fmt.Println("Database and tables created successfully")
    return nil
}

func Connect() (driver.Conn, error) {
    var (
        ctx       = context.Background()
        conn, err = clickhouse.Open(&clickhouse.Options{
            Addr: []string{"localhost:9000"},
            Auth: clickhouse.Auth{
                Database: "todo_db",
                Username: "default",
                Password: "",
            },
            ClientInfo: clickhouse.ClientInfo{
                Products: []struct {
                    Name    string
                    Version string
                }{
                    {Name: "an-example-go-client", Version: "0.1"},
                },
            },
            Debugf: func(format string, v ...interface{}) {
                fmt.Printf(format, v)
            },
			// Remove TLS config for HTTP connection
            // TLS: &tls.Config{
            //     InsecureSkipVerify: true,
            // },
        })
    )

    if err != nil {
        return nil, err
    }

    if err := conn.Ping(ctx); err != nil {
        if exception, ok := err.(*clickhouse.Exception); ok {
            fmt.Printf("Exception [%d] %s \n%s\n", exception.Code, exception.Message, exception.StackTrace)
        }
        return nil, err
    }
    return conn, nil
}
