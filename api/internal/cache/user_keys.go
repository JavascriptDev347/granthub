package cache

// Kalitlar faqat shu yerda yasaladi, service ichida qo'lda yozilmaydi.

func OtpByUserEmailKey(email string) string {
	return "otp:activate:" + email
}

func OtpAttemptsByUserEmailKey(email string) string {
	return "otp:attempts:activate:" + email
}
