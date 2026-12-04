// Command admin creates an admin console account, or sets a new password for an existing one.
//
//	cd server && go run ./cmd/admin -email you@example.com -password 'a-strong-password' [-name 'Your Name']
//
// Uses DATABASE_URL like the API server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/config"
	"golang.org/x/crypto/bcrypt"
)

const minPasswordLength = 8

func main() {
	email := flag.String("email", "", "admin email (login)")
	password := flag.String("password", "", "password, at least 8 characters")
	name := flag.String("name", "Admin", "display name (new accounts)")
	flag.Parse()

	if *email == "" || len(*password) < minPasswordLength {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/admin -email you@example.com -password '<at least 8 characters>' [-name 'Your Name']")
		os.Exit(2)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, config.Load().DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	var created bool
	err = pool.QueryRow(ctx,
		`INSERT INTO admin_users (email, password_hash, name) VALUES ($1, $2, $3)
		 ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash
		 RETURNING (xmax = 0)`,
		*email, string(hash), *name,
	).Scan(&created)
	if err != nil {
		log.Fatalf("save admin: %v", err)
	}
	if created {
		fmt.Printf("Created admin %s\n", *email)
	} else {
		fmt.Printf("Updated password for %s\n", *email)
	}
}
