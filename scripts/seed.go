package main

import (
	"context"
	"log"
	"os"

	"library-management-api/internal/config"
	"library-management-api/internal/database"
	"library-management-api/internal/platform/password"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	hasher := password.NewHasher(cfg.BcryptCost)

	seedUser(ctx, db, "Admin User", "admin@library.local", "admin12345", "ADMIN", hasher)
	seedUser(ctx, db, "Librarian One", "librarian@library.local", "librarian123", "LIBRARIAN", hasher)
	seedUser(ctx, db, "John Member", "member@library.local", "member12345", "MEMBER", hasher)

	log.Println("Seeding complete")
}

func seedUser(ctx context.Context, db *database.DB, name, email, pass, role string, hasher *password.Hasher) {
	var existingID string
	err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&existingID)
	if err == nil {
		log.Printf("user %s already exists", email)
		return
	}

	hash, err := hasher.Hash(pass)
	if err != nil {
		log.Fatal(err)
	}

	var userID string
	err = db.Pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, status)
		VALUES ($1, $2, $3, 'ACTIVE') RETURNING id
	`, name, email, hash).Scan(&userID)
	if err != nil {
		log.Fatalf("create user: %v", err)
	}

	_, err = db.Pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2
	`, userID, role)
	if err != nil {
		log.Fatalf("assign role: %v", err)
	}

	if role == "MEMBER" {
		memberCode := "MEM-" + uuid.NewString()[:8]
		_, err = db.Pool.Exec(ctx, `
			INSERT INTO members (user_id, member_code, status)
			VALUES ($1, $2, 'ACTIVE')
		`, userID, memberCode)
		if err != nil {
			log.Fatalf("create member: %v", err)
		}
	}

	log.Printf("created user %s (role=%s)", email, role)
}

var _ = os.Getenv
var _ = bcrypt.DefaultCost