package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"gopkg.in/gomail.v2"
)

func GenerateConfirmationToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func SendConfirmationEmail(data schemas.EmailConfirmation) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SMTP_FROM"))
	m.SetHeader("To", data.Email)
	m.SetHeader("Subject", "Confirmação de Conta - Nutritiouz")

	confirmationLink := fmt.Sprintf("%s/api/auth/confirm?token=%s",
		os.Getenv("APP_URL"), data.Token)

	body := fmt.Sprintf(`
        <h1>Olá, %s!</h1>
        <p>Obrigado por se cadastrar no Nutritiouz.</p>
        <p>Para confirmar sua conta, clique no link abaixo:</p>
        <a href="%s">Confirmar Conta</a>
        <p>Este link expira em 24 horas.</p>
    `,
		data.Name, confirmationLink)

	m.SetBody("text/html", body)

	d := gomail.NewDialer(
		os.Getenv("SMTP_HOST"),
		587,
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
	)

	return d.DialAndSend(m)
}
