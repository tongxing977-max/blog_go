package utils

import (
    "fmt"
    "net/smtp"
)



func SendEmail(to, subject, body, from, password string) error {
    host := "smtp.qq.com"
    port := "587"
    addr := host + ":" + port

    auth := smtp.PlainAuth("", from, password, host)

    msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", to, subject, body))

    return smtp.SendMail(addr, auth, from, []string{to}, msg)
}