package db

import (
	"context"
	"database/sql"

	"social-network/backend/internal/models"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(ctx context.Context, user *models.User) error {
	const query = `
    INSERT INTO users (
        email, password_hash, first_name, last_name, nickname, about, avatar_url, date_of_birth, profile_privacy
    ) VALUES (
        ?, ?, ?, ?, ?, ?, ?, ?, ?
    )`

	result, err := s.db.ExecContext(ctx, query,
		user.Email,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		nullableString(user.Nickname),
		nullableString(user.About),
		nullableString(user.AvatarURL),
		user.DateOfBirth,
		user.ProfilePrivacy,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id

	row := s.db.QueryRowContext(ctx, `SELECT created_at, updated_at FROM users WHERE id = ?`, id)
	if err := row.Scan(&user.CreatedAt, &user.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (s *UserStore) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = `
    SELECT
        id,
        email,
        password_hash,
        first_name,
        last_name,
        nickname,
        about,
        avatar_url,
        date_of_birth,
        profile_privacy,
        created_at,
        updated_at
    FROM users
    WHERE email = ?
    LIMIT 1`

	row := s.db.QueryRowContext(ctx, query, email)

	var (
		nickname sql.NullString
		about    sql.NullString
		avatar   sql.NullString
		user     models.User
	)

	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&nickname,
		&about,
		&avatar,
		&user.DateOfBirth,
		&user.ProfilePrivacy,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if nickname.Valid {
		user.Nickname = &nickname.String
	}
	if about.Valid {
		user.About = &about.String
	}
	if avatar.Valid {
		user.AvatarURL = &avatar.String
	}

	return &user, nil
}

func (s *UserStore) FindByID(ctx context.Context, id int64) (*models.User, error) {
	const query = `
    SELECT
        id,
        email,
        password_hash,
        first_name,
        last_name,
        nickname,
        about,
        avatar_url,
        date_of_birth,
        profile_privacy,
        created_at,
        updated_at
    FROM users
    WHERE id = ?
    LIMIT 1`

	row := s.db.QueryRowContext(ctx, query, id)

	var (
		nickname sql.NullString
		about    sql.NullString
		avatar   sql.NullString
		user     models.User
	)

	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&nickname,
		&about,
		&avatar,
		&user.DateOfBirth,
		&user.ProfilePrivacy,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if nickname.Valid {
		user.Nickname = &nickname.String
	}
	if about.Valid {
		user.About = &about.String
	}
	if avatar.Valid {
		user.AvatarURL = &avatar.String
	}

	return &user, nil
}

func nullableString(val *string) interface{} {
	if val == nil {
		return nil
	}
	return *val
}
