package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
)

type store struct{ *memstore.MemStore }

func (s store) FindCtx(_ context.Context, token string) ([]byte, bool, error) {
	return s.MemStore.Find(token)
}

func (s store) CommitCtx(_ context.Context, token string, b []byte, end time.Time) error {
	return s.MemStore.Commit(token, b, end)
}

func (s store) Commit(string, []byte, time.Time) error { return errors.New("no customer") }

func main() {
	sessions := scs.New()
	sessions.Store = store{memstore.New()}
	ctx, err := sessions.Load(context.Background(), "")
	if err != nil {
		panic(err)
	}
	token, _, err := sessions.Commit(ctx)
	if os.Args[1] == "tenant-store" && err != nil || os.Args[1] == "hashed-sessions" && len(token) != 43 {
		fmt.Println(len(token), err)
		os.Exit(1)
	}
}
