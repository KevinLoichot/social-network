package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

// NewUserRepository creates a userRepository backed by the given database.
func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

// Create inserts a new user and sets user.ID to the auto-generated primary key.
func (r *userRepository) Create(user *domain.User) error {
	isPublic := 0
	if user.IsPublic {
		isPublic = 1
	}
	res, err := r.db.Exec(
		`INSERT INTO users (username, email, password, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_public)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.Username, user.Email, user.Password,
		user.FirstName, user.LastName, user.DateOfBirth,
		nullableString(user.Avatar), nullableString(user.Nickname), nullableString(user.AboutMe),
		isPublic,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

// GetByID retrieves a user by their primary key. Returns nil, nil if not found.
func (r *userRepository) GetByID(id int64) (*domain.User, error) {
	row := r.db.QueryRow(
		`SELECT id, username, email, password, first_name, last_name, date_of_birth,
		        COALESCE(avatar,''), COALESCE(nickname,''), COALESCE(about_me,''), is_public, created_at
		 FROM users WHERE id = ?`, id)
	return scanUser(row)
}

// GetByEmail retrieves a user by their email address. Returns nil, nil if not found.
func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	row := r.db.QueryRow(
		`SELECT id, username, email, password, first_name, last_name, date_of_birth,
		        COALESCE(avatar,''), COALESCE(nickname,''), COALESCE(about_me,''), is_public, created_at
		 FROM users WHERE email = ?`, email)
	return scanUser(row)
}

// GetByUsername retrieves a user by their username. Returns nil, nil if not found.
func (r *userRepository) GetByUsername(username string) (*domain.User, error) {
	row := r.db.QueryRow(
		`SELECT id, username, email, password, first_name, last_name, date_of_birth,
		        COALESCE(avatar,''), COALESCE(nickname,''), COALESCE(about_me,''), is_public, created_at
		 FROM users WHERE username = ?`, username)
	return scanUser(row)
}

// UpdatePrivacy sets the is_public flag for a user.
func (r *userRepository) UpdatePrivacy(userID int64, isPublic bool) error {
	val := 0
	if isPublic {
		val = 1
	}
	_, err := r.db.Exec("UPDATE users SET is_public = ? WHERE id = ?", val, userID)
	return err
}

// GetAll returns all users (id and username only — used for listings).
func (r *userRepository) GetAll() ([]domain.User, error) {
	rows, err := r.db.Query("SELECT id, username FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// scanUser reads a full user row from a QueryRow result.
func scanUser(row *sql.Row) (*domain.User, error) {
	u := &domain.User{}
	var isPublic int
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.Password,
		&u.FirstName, &u.LastName, &u.DateOfBirth,
		&u.Avatar, &u.Nickname, &u.AboutMe,
		&isPublic, &u.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.IsPublic = isPublic == 1
	return u, nil
}

// nullableString returns nil if s is empty, otherwise the string value.
// Allows storing optional fields as NULL in SQLite.
func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
