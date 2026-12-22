package hasher

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	iterations = 3
	memoryKiB  = 64 * 1024
	threads    = 4
	saltLength = 16
	keyLength  = 32
)

var errInvalidHash = errors.New("hasher: hash formati noto'g'ri")

// Argon2ID service'larga interfeys orqali beriladi.
type Argon2ID struct{}

func NewArgon2ID() *Argon2ID { return &Argon2ID{} }

func (*Argon2ID) Hash(password string) (string, error) { return Hash(password) }

func (*Argon2ID) Verify(password, encoded string) (bool, error) { return Verify(password, encoded) }

// Hash paroldan bazaga yoziladigan qatorni yasaydi:
// $argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
//
// Salt har safar tasodifiy, shuning uchun bir xil parol
// har gal boshqa natija beradi.
func Hash(password string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("hasher: salt: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, threads, keyLength)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, iterations, threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify parol shu hash'ga mosligini tekshiradi.
// Parametrlar hash ichidan o'qiladi: keyin konstantalarni
// kuchaytirsak ham eski parollar ishlayveradi.
func Verify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errInvalidHash
	}

	var memory, time uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &parallelism); err != nil || time == 0 || parallelism == 0 {
		return false, errInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errInvalidHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != keyLength {
		return false, errInvalidHash
	}

	got := argon2.IDKey([]byte(password), salt, time, memory, parallelism, keyLength)

	// Oddiy solishtirish birinchi farqda to'xtaydi va vaqt orqali
	// ma'lumot beradi. Bu funksiya doim bir xil vaqt ishlaydi.
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
