package db

import (
	"database/sql"
	"errors"
	"time"

	"github.com/gofrs/uuid"
)

const (
	PrivacyPublic    = "public"
	PrivacyFollowers = "followers"
	PrivacyPrivate   = "private"
)

type Post struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	Content    string `json:"content"`
	Attachment string `json:"attachment,omitempty"`
	Privacy    string `json:"privacy"`
	CreatedAt  string `json:"created_at"`
}

type Comment struct {
	ID         string `json:"id"`
	PostID     string `json:"post_id"`
	UserID     string `json:"user_id"`
	Content    string `json:"content"`
	Attachment string `json:"attachment,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type PostStore struct {
	db *sql.DB
}

func NewPostStore(db *sql.DB) *PostStore {
	return &PostStore{db: db}
}

func (s *PostStore) CreatePost(userID, content, attachment, privacy string, allowedViewers []string) (*Post, error) {
	if privacy == "" {
		privacy = PrivacyPublic
	}
	switch privacy {
	case PrivacyPublic, PrivacyFollowers, PrivacyPrivate:
	default:
		return nil, errors.New("invalid privacy")
	}

	id, _ := uuid.NewV4()
	now := time.Now().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec(`
		INSERT INTO posts (id, user_id, content, attachment, privacy, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id.String(), userID, content, attachment, privacy, now); err != nil {
		return nil, err
	}

	if privacy == PrivacyPrivate && len(allowedViewers) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO post_audience (post_id, viewer_id) VALUES (?, ?)`)
		if err != nil {
			return nil, err
		}
		defer stmt.Close()
		for _, v := range allowedViewers {
			if _, err := stmt.Exec(id.String(), v); err != nil {
				return nil, err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return &Post{
		ID:         id.String(),
		UserID:     userID,
		Content:    content,
		Attachment: attachment,
		Privacy:    privacy,
		CreatedAt:  now,
	}, nil
}

func (s *PostStore) UpdatePost(authorID, postID, content, attachment, privacy string, allowedViewers []string) (*Post, error) {
	var owner string
	if err := s.db.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&owner); err != nil {
		return nil, err
	}
	if owner != authorID {
		return nil, errors.New("forbidden")
	}
	if privacy != "" && privacy != PrivacyPublic && privacy != PrivacyFollowers && privacy != PrivacyPrivate {
		return nil, errors.New("invalid privacy")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	_, err = tx.Exec(`UPDATE posts SET content = ?, attachment = ?, privacy = ? WHERE id = ?`,
		content, attachment, privacy, postID)
	if err != nil {
		return nil, err
	}

	// reset audience
	if _, err = tx.Exec(`DELETE FROM post_audience WHERE post_id = ?`, postID); err != nil {
		return nil, err
	}
	if privacy == PrivacyPrivate && len(allowedViewers) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO post_audience (post_id, viewer_id) VALUES (?, ?)`)
		if err != nil {
			return nil, err
		}
		defer stmt.Close()
		for _, v := range allowedViewers {
			if _, err := stmt.Exec(postID, v); err != nil {
				return nil, err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetPostByID(postID)
}

func (s *PostStore) DeletePost(authorID, postID string) error {
	res, err := s.db.Exec(`DELETE FROM posts WHERE id = ? AND user_id = ?`, postID, authorID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found or forbidden")
	}
	return nil
}

func (s *PostStore) GetPostByID(postID string) (*Post, error) {
	var p Post
	if err := s.db.QueryRow(`
		SELECT id, user_id, content, attachment, privacy, created_at
		FROM posts WHERE id = ?`, postID).
		Scan(&p.ID, &p.UserID, &p.Content, &p.Attachment, &p.Privacy, &p.CreatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *PostStore) GetFeed(viewerID string, limit, offset int) ([]Post, error) {
	rows, err := s.db.Query(`
SELECT p.id, p.user_id, p.content, p.attachment, p.privacy, p.created_at
FROM posts p
WHERE
  p.user_id = ? -- own
  OR p.privacy = 'public'
  OR (p.privacy = 'followers' AND EXISTS (
       SELECT 1 FROM followers f
       WHERE f.followed_id = p.user_id
         AND f.follower_id = ?
         AND f.status = 'accepted'))
  OR (p.privacy = 'private' AND EXISTS (
       SELECT 1 FROM post_audience a
       WHERE a.post_id = p.id
         AND a.viewer_id = ?))
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?`, viewerID, viewerID, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.Attachment, &p.Privacy, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *PostStore) GetUserTimeline(viewerID, profileUserID string, limit, offset int) ([]Post, error) {
	rows, err := s.db.Query(`
SELECT p.id, p.user_id, p.content, p.attachment, p.privacy, p.created_at
FROM posts p
WHERE p.user_id = ?
  AND (
    p.user_id = ? -- owner sees all
    OR p.privacy = 'public'
    OR (p.privacy = 'followers' AND EXISTS (
         SELECT 1 FROM followers f
         WHERE f.followed_id = p.user_id
           AND f.follower_id = ?
           AND f.status = 'accepted'))
    OR (p.privacy = 'private' AND EXISTS (
         SELECT 1 FROM post_audience a
         WHERE a.post_id = p.id
           AND a.viewer_id = ?))
  )
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?`, profileUserID, viewerID, viewerID, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.Attachment, &p.Privacy, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *PostStore) CreateComment(userID, postID, content, attachment string) (*Comment, error) {
	// Verify visibility quickly
	var authorID, privacy string
	if err := s.db.QueryRow(`SELECT user_id, privacy FROM posts WHERE id = ?`, postID).Scan(&authorID, &privacy); err != nil {
		return nil, err
	}
	allowed := false
	switch privacy {
	case PrivacyPublic:
		allowed = true
	case PrivacyFollowers:
		if userID == authorID {
			allowed = true
		} else {
			var x int
			_ = s.db.QueryRow(`
				SELECT 1 FROM followers f
				WHERE f.follower_id = ? AND f.followed_id = ? AND f.status='accepted'`,
				userID, authorID).Scan(&x)
			if x == 1 {
				allowed = true
			}
		}
	case PrivacyPrivate:
		if userID == authorID {
			allowed = true
		} else {
			var x int
			_ = s.db.QueryRow(`
				SELECT 1 FROM post_audience WHERE post_id = ? AND viewer_id = ?`,
				postID, userID).Scan(&x)
			if x == 1 {
				allowed = true
			}
		}
	}
	if !allowed {
		return nil, errors.New("forbidden")
	}

	id, _ := uuid.NewV4()
	now := time.Now().Format(time.RFC3339)

	if _, err := s.db.Exec(`
		INSERT INTO comments (id, post_id, user_id, content, attachment, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id.String(), postID, userID, content, attachment, now); err != nil {
		return nil, err
	}

	return &Comment{
		ID:         id.String(),
		PostID:     postID,
		UserID:     userID,
		Content:    content,
		Attachment: attachment,
		CreatedAt:  now,
	}, nil
}

func (s *PostStore) GetComments(postID string, limit, offset int) ([]Comment, error) {
	rows, err := s.db.Query(`
		SELECT id, post_id, user_id, content, attachment, created_at
		FROM comments
		WHERE post_id = ?
		ORDER BY created_at ASC
		LIMIT ? OFFSET ?`, postID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Comment
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.Attachment, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
