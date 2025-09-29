package main

import (
        "context"
        "crypto/tls"
        "fmt"
        "log"
		"os"
		"github.com/joho/godotenv"
        "github.com/ClickHouse/clickhouse-go/v2"
        "github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Fatalf("Erro ao carregar .env: %v", err)
    }

    conn, err := connect()
    if err != nil {
        log.Fatalf("Erro ao conectar ao banco: %v", err)
    }
    defer conn.Close()
}

func connect() (driver.Conn, error) {
        var (
                ctx       = context.Background()
                conn, err = clickhouse.Open(&clickhouse.Options{
                        Addr: []string{os.Getenv("CLICK_HOUSE_HOSTNAME")},
                        Auth: clickhouse.Auth{
                                Database: os.Getenv("CLICK_HOUSE_DATABASE"),
                                Username: os.Getenv("CLICK_HOUSE_USERNAME"),
                                Password: os.Getenv("CLICK_HOUSE_PASSWORD"),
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
                        TLS: &tls.Config{
                                InsecureSkipVerify: true,
                        },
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
