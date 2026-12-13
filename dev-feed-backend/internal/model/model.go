// Package model define as entidades e os DTOs de resposta (JSON em camelCase, como no .NET).
package model

import "time"

// User é o usuário autenticado. Password nunca é serializado.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}

// PostAuthor é o autor resumido exibido em cada post.
type PostAuthor struct {
	AuthorID int64  `json:"authorId"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

// Post é uma publicação do feed.
type Post struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	CreatedAt time.Time  `json:"createdAt"`
	Author    PostAuthor `json:"author"`
}

// DeletePostResponse é a resposta de DELETE /posts/{id}.
type DeletePostResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// AuthResponse é a resposta de register e login.
type AuthResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         User   `json:"user"`
}

// TokenResponse é a resposta de refresh.
type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
