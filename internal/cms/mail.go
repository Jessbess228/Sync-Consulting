package cms

import (
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

type Booking struct {
	Name, Email, Phone, Message string
	Txt, Call                   bool
}

// Format email. send via the gmail smtp
func sendBookingEmail(config Config, booking Booking) error {
	smtpConfig := config.SMTP
	if smtpConfig.User == "" || smtpConfig.Pass == "" {
		return fmt.Errorf("SMTP not configured")
	}

	host := smtpConfig.Host
	if host == "" {
		host = "smtp.gmail.com"
	}
	port := smtpConfig.Port
	if port == "" {
		port = "587"
	}
	addr := net.JoinHostPort(host, port)

	text := fmt.Sprintf(
		"Name: %s\nEmail: %s\nPhone: %s\nTxt: %s\nCall: %s\n\nMessage:\n%s",
		booking.Name, dash(booking.Email), dash(booking.Phone), yes(booking.Txt), yes(booking.Call), dash(booking.Message),
	)

	var headers strings.Builder
	fmt.Fprintf(&headers, "From: \"Sync Consulting\" <%s>\r\n", smtpConfig.User)
	fmt.Fprintf(&headers, "To: %s\r\n", config.BookingTo)
	if booking.Email != "" {
		fmt.Fprintf(&headers, "Reply-To: %s\r\n", booking.Email)
	}
	fmt.Fprintf(&headers, "Subject: Sync - Booking from %s\r\n", booking.Name)
	headers.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n")
	message := append([]byte(headers.String()), text...)

	auth := smtp.PlainAuth("", smtpConfig.User, smtpConfig.Pass, host)
	return smtp.SendMail(addr, auth, smtpConfig.User, []string{config.BookingTo}, message)
}

// If they left a field blank, put a dash in the email so it doesn't look broken.
func dash(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

// Turn “text me / call me” checkboxes into yes or no in the email.
func yes(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}
