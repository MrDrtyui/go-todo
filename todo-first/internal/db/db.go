package db

import (
	"context"
	"log"
	"todo/ent"

	_ "github.com/lib/pq"
)

type Client struct {
	Ent *ent.Client
}

func NewClient(dsn string) *Client {
	cli, err := ent.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to open connect with postgres", err.Error())
	}

	if err := cli.Schema.Create(context.Background()); err != nil {
		log.Fatal("Error to create migrations", err.Error())
	}

	return &Client{Ent: cli}
}

func (cli *Client) Close() {
	cli.Ent.Close()
}
