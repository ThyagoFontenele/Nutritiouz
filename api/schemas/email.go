package schemas

import "time"

type EmailConfirmation struct {
	UserID    uint   `json:"userId"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Token     string `json:"token"`
	CreatedAt string `json:"createdAt"`
}

type EmailConfirmationToken struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userId"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Used      bool      `json:"used"`
	CreatedAt time.Time `json:"createdAt"`
}
