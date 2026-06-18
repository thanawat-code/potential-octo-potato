package db

import (
	"context"
	"fmt"
	"log"

	"github.com/thanawat-code/potential-octo-potato/prisma/db"
)

// Client wraps the Prisma client.
type Client struct {
	Prisma *db.PrismaClient
}

// NewClient initializes the Prisma client, attempts to connect, and returns the wrapper.
func NewClient() (*Client, error) {
	client := db.NewClient()

	if err := client.Prisma.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to database via Prisma: %w", err)
	}

	return &Client{
		Prisma: client,
	}, nil
}

// Disconnect gracefully closes the Prisma client connection.
func (c *Client) Disconnect() {
	if err := c.Prisma.Prisma.Disconnect(); err != nil {
		log.Printf("error disconnecting from database: %v", err)
	}
}

// Ping performs a lightweight query to check if the DB connection is healthy.
// Since prisma-client-go doesn't have a direct `Ping` method on the underlying engine,
// we just do a raw query as a simple healthcheck.
func (c *Client) Ping(ctx context.Context) error {
	var result []struct {
		Result int `json:"result"`
	}
	// A simple SELECT 1 checks DB connectivity without depending on specific tables.
	err := c.Prisma.Prisma.QueryRaw("SELECT 1 as result").Exec(ctx, &result)
	if err != nil {
		return fmt.Errorf("healthcheck ping failed: %w", err)
	}
	return nil
}
