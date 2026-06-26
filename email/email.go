package email

import (
	"fmt"
	gomail "gopkg.in/mail.v2"
)

func SendInvoiceEmail(targetEmail string, pdfPath string) {
	m := gomail.NewMessage()
	m.SetHeader("From", "rakiblp6@gmail.com")
	m.SetHeader("To", targetEmail)
	m.SetHeader("Subject", "Your Order Invoice - Paid")
	m.SetBody("text/html", "Hello, <br><br> Please find your attached invoice for the recent order.")
	
	// PDF ফাইলটি অ্যাটাচ করা
	m.Attach(pdfPath)

	// SMTP কনফিগারেশন (Gmail)
	d := gomail.NewDialer("smtp.gmail.com", 587, "your-email@gmail.com", "your-app-password")

	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("❌ Failed to send email: %v\n", err)
	} else {
		fmt.Println("📧 Email sent successfully with PDF attachment!")
	}
}
