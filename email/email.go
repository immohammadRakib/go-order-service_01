package email

import (
	"fmt"
	"go-order-service_01/config" // 💡 .env থেকে ডাটা নেওয়ার জন্য এটি লাগবে
	gomail "gopkg.in/mail.v2"
)

func SendInvoiceEmail(targetEmail string, pdfPath string) {
	// ১. .env থেকে আপনার জিমেইল এবং অ্যাপ পাসওয়ারড রিড করা
	senderEmail := config.GetEnv("EMAIL_USER")
	appPassword := config.GetEnv("EMAIL_PASS")

	m := gomail.NewMessage()
	m.SetHeader("From", senderEmail) // 💡 rakiblp6@gmail.com এর বদলে ভ্যারিয়েবল ব্যবহার
	m.SetHeader("To", targetEmail)
	m.SetHeader("Subject", "Your Order Invoice - Paid")
	m.SetBody("text/html", "Hello, <br><br> Please find your attached invoice for the recent order.")
	
	// ২. PDF ফাইলটি অ্যাটাচ করা
	m.Attach(pdfPath)

	// ৩. SMTP কনফিগারেশন (Gmail)
	// 'your-app-password' এর জায়গায় এখন .env থেকে আসা পাসওয়ার্ডটি বসবে
	d := gomail.NewDialer("smtp.gmail.com", 587, senderEmail, appPassword)

	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("❌ Failed to send email to %s: %v\n", targetEmail, err)
	} else {
		fmt.Printf("📧 Email sent successfully to %s with PDF attachment!\n", targetEmail)
	}
}
