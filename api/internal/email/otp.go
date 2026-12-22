package email

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"text/template"
	"time"

	_ "embed"

	"github.com/JavascriptDev347/granthub.git/internal/i18n"
)

//go:embed otp-template.html
var otpTemplateSource string

var otpTemplate = mustParseTemplate("otp", otpTemplateSource)

type OtpData struct {
	Email    string
	FullName string
	Language string
	Otp      string
	TTL      time.Duration
}

// Sender xatlarni SMTP orqali yuboradi.
type Sender struct {
	config     Config
	translator *i18n.Translator
}

func NewSender(config Config, translator *i18n.Translator) *Sender {
	return &Sender{config: config, translator: translator}
}

// SendOtp tasdiqlash kodini foydalanuvchi tilida yuboradi.
func (s *Sender) SendOtp(ctx context.Context, data OtpData) error {
	translate := func(key, param string) string {
		return s.translator.Translate(data.Language, "email.otp."+key, param)
	}

	// html/template ismni o'zi escape qiladi: ismga HTML yozib bo'lmaydi.
	var body bytes.Buffer
	err := otpTemplate.Execute(&body, map[string]string{
		"Language": data.Language,
		"Greeting": translate("greeting", data.FullName),
		"Text":     translate("text", ""),
		"Otp":      data.Otp,
		"Expires":  translate("expires", strconv.Itoa(int(data.TTL.Minutes()))),
		"Ignore":   translate("ignore", ""),
	})
	if err != nil {
		return fmt.Errorf("email.SendOtp: %w", err)
	}

	if err := s.send(ctx, data.Email, translate("subject", ""), body.Bytes()); err != nil {
		return fmt.Errorf("email.SendOtp: %w", err)
	}
	return nil
}

// mustParseTemplate bo'sh shablon bilan serverni ishga tushirmaydi:
// go:embed ishlamay qolsa, bu bo'sh xat ketganda emas, darrov bilinadi.
func mustParseTemplate(name, source string) *template.Template {
	if source == "" {
		panic("email: " + name + " shabloni bo'sh, go:embed qatorini tekshiring")
	}
	return template.Must(template.New(name).Parse(source))
}
