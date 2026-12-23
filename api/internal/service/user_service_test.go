package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/JavascriptDev347/granthub.git/internal/cache"
	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/email"
	"github.com/google/uuid"
)

// Bazasiz, Redis'siz va SMTP'siz tekshirish uchun soxta bog'liqliklar.

type fakeUsers map[string]*domain.User

func (f fakeUsers) Create(_ context.Context, user *domain.User) error {
	user.ID = uuid.New()
	f[user.Email] = user
	return nil
}

func (f fakeUsers) FindByID(context.Context, uuid.UUID) (*domain.User, error) {
	return nil, domain.ErrNotFound
}

func (f fakeUsers) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	if user, ok := f[email]; ok {
		return user, nil
	}
	return nil, domain.ErrNotFound
}

func (f fakeUsers) ActivateUser(_ context.Context, email string) error {
	f[email].Status = domain.UserStatusActive
	return nil
}

type fakeCache struct {
	values   map[string][]byte
	counters map[string]int64
}

func (f *fakeCache) Get(_ context.Context, key string, destination any) error {
	value, ok := f.values[key]
	if !ok {
		return cache.ErrCacheMiss
	}
	return json.Unmarshal(value, destination)
}

func (f *fakeCache) Set(_ context.Context, key string, value any, _ time.Duration) error {
	data, err := json.Marshal(value)
	f.values[key] = data
	return err
}

func (f *fakeCache) Delete(_ context.Context, keys ...string) error {
	for _, key := range keys {
		delete(f.values, key)
		delete(f.counters, key)
	}
	return nil
}

func (f *fakeCache) Increment(_ context.Context, key string, _ time.Duration) (int64, error) {
	f.counters[key]++
	return f.counters[key], nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(value string) (string, error)          { return "hash:" + value, nil }
func (fakeHasher) Verify(value, encoded string) (bool, error) { return "hash:"+value == encoded, nil }

type fakeSender struct {
	sent []email.OtpData
	err  error
}

func (f *fakeSender) SendOtp(_ context.Context, data email.OtpData) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, data)
	return nil
}

func setup() (*UserService, fakeUsers, *fakeSender) {
	users := fakeUsers{}
	sender := &fakeSender{}
	store := &fakeCache{values: map[string][]byte{}, counters: map[string]int64{}}
	return NewUserService(users, store, fakeHasher{}, sender), users, sender
}

func register(t *testing.T, service *UserService) {
	t.Helper()

	user := &domain.User{Email: "ali@mail.uz", FullName: "Ali", Language: "ru"}
	if err := service.Register(context.Background(), user, "parol12345"); err != nil {
		t.Fatalf("Register: %v", err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()

	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != code {
		t.Errorf("%s kutilgan, keldi: %v", code, err)
	}
}

func TestRegisterAndActivate(t *testing.T) {
	service, users, sender := setup()
	register(t, service)

	if len(sender.sent) != 1 || len(sender.sent[0].Otp) != 6 || sender.sent[0].Language != "ru" {
		t.Fatalf("xat noto'g'ri: %+v", sender.sent)
	}
	if users["ali@mail.uz"].Status != domain.UserStatusPending {
		t.Error("yangi foydalanuvchi pending bo'lishi kerak")
	}
	if users["ali@mail.uz"].PasswordHash != "hash:parol12345" {
		t.Error("parol hash qilinmagan")
	}

	user, err := service.ActivateUser(context.Background(), "ali@mail.uz", sender.sent[0].Otp)
	if err != nil || !user.IsActive() {
		t.Fatalf("ActivateUser: %v", err)
	}

	_, err = service.ActivateUser(context.Background(), "ali@mail.uz", sender.sent[0].Otp)
	wantCode(t, err, "OTP_INVALID") // kod bir martalik
}

func TestRegisterTakenEmailSendsNothing(t *testing.T) {
	service, _, sender := setup()
	register(t, service)

	err := service.Register(context.Background(), &domain.User{Email: "ali@mail.uz"}, "parol12345")
	wantCode(t, err, "EMAIL_TAKEN")
	if len(sender.sent) != 1 {
		t.Error("band emailga xat ketdi")
	}
}

func TestRegisterDoesNotSaveWhenEmailFails(t *testing.T) {
	service, users, sender := setup()
	sender.err = errors.New("smtp ishlamayapti")

	if err := service.Register(context.Background(), &domain.User{Email: "ali@mail.uz"}, "parol12345"); err == nil {
		t.Fatal("xato kutilgan edi")
	}
	if len(users) != 0 {
		t.Error("xat ketmagan bo'lsa ham foydalanuvchi saqlandi")
	}
}

func TestOtpAttemptsAreLimited(t *testing.T) {
	ctx := context.Background()
	service, _, sender := setup()
	register(t, service)

	for range otpMaxAttempts {
		_, err := service.ActivateUser(ctx, "ali@mail.uz", "xato00")
		wantCode(t, err, "OTP_INVALID")
	}

	// Limitdan keyin to'g'ri kod ham o'tmaydi.
	_, err := service.ActivateUser(ctx, "ali@mail.uz", sender.sent[0].Otp)
	wantCode(t, err, "OTP_ATTEMPTS_EXCEEDED")

	// Yangi kod so'ralsa, yana urinish mumkin.
	if err := service.ResendOtp(ctx, "ali@mail.uz"); err != nil {
		t.Fatalf("ResendOtp: %v", err)
	}
	if _, err := service.ActivateUser(ctx, "ali@mail.uz", sender.sent[1].Otp); err != nil {
		t.Errorf("yangi kod ishlamadi: %v", err)
	}

	wantCode(t, service.ResendOtp(ctx, "ali@mail.uz"), "USER_ALREADY_ACTIVE")
}

func (f fakeUsers) Update(_ context.Context, user *domain.User) error {
	f[user.Email] = user
	return nil
}

func (f fakeUsers) List(context.Context, int, int, string) ([]domain.User, int64, error) {
	return nil, 0, nil
}
