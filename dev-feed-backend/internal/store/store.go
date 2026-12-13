// Package store executa as consultas SQL do Dev Feed.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/william-franco/dev-feed-backend/internal/model"
)

// ErrNotFound indica registro inexistente.
var ErrNotFound = errors.New("não encontrado")

// ErrConflict indica violação de unicidade (email).
var ErrConflict = errors.New("conflito")

// timeLayout é de largura fixa e UTC, para que a comparação textual no SQLite respeite a ordem cronológica.
const timeLayout = "2006-01-02T15:04:05.000Z"

// Store encapsula o acesso ao SQLite.
type Store struct {
	db *sql.DB
}

// New cria o store a partir de uma conexão aberta.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// RefreshRecord é um refresh token ativo com o usuário dono.
type RefreshRecord struct {
	ID     int64
	UserID int64
}

// ---------- Usuários e tokens ----------

// CreateUser insere um usuário. Retorna ErrConflict se o email já existir.
func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Users (Name, Email, Password, CreatedAt, UpdatedAt) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, fmtTime(now), fmtTime(now))
	if err != nil {
		if isUnique(err) {
			return model.User{}, ErrConflict
		}
		return model.User{}, fmt.Errorf("inserir usuário: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.User{ID: id, Name: name, Email: email, Password: passwordHash, CreatedAt: now}, nil
}

// UserByEmail busca o usuário pelo email (já normalizado).
func (s *Store) UserByEmail(ctx context.Context, email string) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Email = ?`, email)
}

// UserByID busca o usuário pelo ID.
func (s *Store) UserByID(ctx context.Context, id int64) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Id = ?`, id)
}

func (s *Store) queryUser(ctx context.Context, query string, arg any) (model.User, error) {
	var u model.User
	var created string
	err := s.db.QueryRowContext(ctx, query, arg).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("consultar usuário: %w", err)
	}
	u.CreatedAt = parseTime(created)
	return u, nil
}

// SaveRefreshToken persiste um refresh token.
func (s *Store) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO RefreshTokens (UserId, Token, ExpiresAt, RevokedAt) VALUES (?, ?, ?, NULL)`,
		userID, token, fmtTime(expiresAt))
	if err != nil {
		return fmt.Errorf("salvar refresh token: %w", err)
	}
	return nil
}

// ActiveRefreshToken retorna o refresh token se existir, não estiver revogado e não tiver expirado.
func (s *Store) ActiveRefreshToken(ctx context.Context, token string) (RefreshRecord, error) {
	var rec RefreshRecord
	var expires string
	err := s.db.QueryRowContext(ctx,
		`SELECT Id, UserId, ExpiresAt FROM RefreshTokens WHERE Token = ? AND RevokedAt IS NULL`,
		token).Scan(&rec.ID, &rec.UserID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return RefreshRecord{}, ErrNotFound
	}
	if err != nil {
		return RefreshRecord{}, fmt.Errorf("consultar refresh token: %w", err)
	}
	if !parseTime(expires).After(time.Now().UTC()) {
		return RefreshRecord{}, ErrNotFound
	}
	return rec, nil
}

// RevokeRefreshToken marca o refresh token como revogado (logout ou rotação).
func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE RefreshTokens SET RevokedAt = ? WHERE Token = ? AND RevokedAt IS NULL`,
		fmtTime(time.Now().UTC()), token)
	if err != nil {
		return fmt.Errorf("revogar refresh token: %w", err)
	}
	return nil
}

// ---------- Posts ----------

const postSelect = `
	SELECT p.Id, p.Title, p.Content, p.Latitude, p.Longitude, p.CreatedAt, u.Id, u.Name, u.Email
	FROM Posts p JOIN Users u ON u.Id = p.AuthorId`

// ListPosts lista os posts do mais recente para o mais antigo.
func (s *Store) ListPosts(ctx context.Context) ([]model.Post, error) {
	rows, err := s.db.QueryContext(ctx, postSelect+` ORDER BY p.CreatedAt DESC`)
	if err != nil {
		return nil, fmt.Errorf("listar posts: %w", err)
	}
	defer rows.Close()

	posts := []model.Post{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

// PostByID busca um post com o autor.
func (s *Store) PostByID(ctx context.Context, id int64) (model.Post, error) {
	p, err := scanPost(s.db.QueryRowContext(ctx, postSelect+` WHERE p.Id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Post{}, ErrNotFound
	}
	return p, err
}

// CreatePost insere um post do autor informado e devolve o post com o autor preenchido.
func (s *Store) CreatePost(ctx context.Context, authorID int64, title, content string, lat, lng float64) (model.Post, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Posts (AuthorId, Title, Content, Latitude, Longitude, CreatedAt, UpdatedAt) VALUES (?, ?, ?, ?, ?, ?, NULL)`,
		authorID, title, content, lat, lng, fmtTime(now))
	if err != nil {
		return model.Post{}, fmt.Errorf("inserir post: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.PostByID(ctx, id)
}

// SavePost persiste título, conteúdo e coordenadas de um post.
func (s *Store) SavePost(ctx context.Context, p model.Post, updatedAt time.Time) (model.Post, error) {
	_, err := s.db.ExecContext(ctx,
		`UPDATE Posts SET Title = ?, Content = ?, Latitude = ?, Longitude = ?, UpdatedAt = ? WHERE Id = ?`,
		p.Title, p.Content, p.Latitude, p.Longitude, fmtTime(updatedAt), p.ID)
	if err != nil {
		return model.Post{}, fmt.Errorf("atualizar post: %w", err)
	}
	return s.PostByID(ctx, p.ID)
}

// DeletePost remove um post pelo ID.
func (s *Store) DeletePost(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM Posts WHERE Id = ?`, id)
	if err != nil {
		return fmt.Errorf("remover post: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- Helpers ----------

type scanner interface {
	Scan(dest ...any) error
}

func scanPost(s scanner) (model.Post, error) {
	var p model.Post
	var created string
	if err := s.Scan(&p.ID, &p.Title, &p.Content, &p.Latitude, &p.Longitude, &created,
		&p.Author.AuthorID, &p.Author.Name, &p.Author.Email); err != nil {
		return model.Post{}, err
	}
	p.CreatedAt = parseTime(created)
	return p, nil
}

func fmtTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}

func parseTime(s string) time.Time {
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
