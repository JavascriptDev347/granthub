package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/JavascriptDev347/granthub.git/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	migrationsPath = "file://migrations"
	usage          = "ishlatish: migrate <up | down [qadam] | version | force <versiya>>"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalf("migrate: %v", err)
	}
}

func run(args []string) (err error) {
	if len(args) == 0 {
		return errors.New(usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	m, err := migrate.New(migrationsPath, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("ulanish: %w", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		err = errors.Join(err, sourceErr, databaseErr)
	}()

	switch args[0] {
	case "up":
		err = m.Up()
	case "down":
		err = down(m, args[1:])
	case "version":
		// Versiya pastda baribir chiqariladi.
	case "force":
		err = force(m, args[1:])
	default:
		return errors.New(usage)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("%s: %w", args[0], err)
	}

	return printVersion(m)
}

// down standart holatda bitta migratsiyani qaytaradi, hammasini emas.
func down(m *migrate.Migrate, args []string) error {
	steps := 1
	if len(args) > 0 {
		parsed, err := strconv.Atoi(args[0])
		if err != nil || parsed <= 0 {
			return errors.New("qadam musbat son bo'lishi kerak")
		}
		steps = parsed
	}

	return m.Steps(-steps)
}

// force SQL bajarmaydi, faqat bazadagi versiya raqamini yozib,
// dirty belgisini olib tashlaydi.
func force(m *migrate.Migrate, args []string) error {
	if len(args) != 1 {
		return errors.New("versiya raqami kerak")
	}

	version, err := strconv.Atoi(args[0])
	if err != nil {
		return errors.New("versiya son bo'lishi kerak")
	}

	return m.Force(version)
}

func printVersion(m *migrate.Migrate) error {
	version, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		fmt.Println("versiya: yo'q")
		return nil
	}
	if err != nil {
		return fmt.Errorf("version: %w", err)
	}

	fmt.Printf("versiya: %d, dirty: %t\n", version, dirty)
	return nil
}
