package usecase

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strings"

	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type ClientUsecase interface {
	Create(ctx context.Context, agencyID uuid.UUID, name string) (domain.Client, error)
	List(ctx context.Context, agencyID uuid.UUID) ([]domain.Client, error)
	Delete(ctx context.Context, agencyID uuid.UUID, clientID uuid.UUID) error
}

type clientUsecase struct {
	repo ClientRepository
}

func NewClientUsecase(repo ClientRepository) ClientUsecase {
	return &clientUsecase{repo: repo}
}

var slugInvalidChars = regexp.MustCompile(`[^a-z0-9]+`)

var translitMap = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// slugify транслитерация
func slugify(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if repl, ok := translitMap[r]; ok {
			b.WriteString(repl)
		} else {
			b.WriteRune(r)
		}
	}
	slug := slugInvalidChars.ReplaceAllString(b.String(), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "client"
	}
	return slug
}

// Create генерирует slug и пытается вставить клиента.
func (u *clientUsecase) Create(ctx context.Context, agencyID uuid.UUID, name string) (domain.Client, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Client{}, fmt.Errorf("client name is required")
	}

	baseSlug := slugify(name)
	slug := baseSlug

	for attempt := 0; attempt < 3; attempt++ {
		client := domain.Client{
			AgencyID: agencyID,
			Name:     name,
			Slug:     slug,
		}
		created, err := u.repo.Create(ctx, client)
		if err == nil {
			return created, nil
		}
		if !errors.Is(err, domain.ErrDuplicateSlug) {
			return domain.Client{}, err
		}
		slug = fmt.Sprintf("%s-%s", baseSlug, randomSuffix(6))
	}
	return domain.Client{}, fmt.Errorf("failed to generate unique slug after retries")
}

func (u *clientUsecase) List(ctx context.Context, agencyID uuid.UUID) ([]domain.Client, error) {
	return u.repo.List(ctx, agencyID)
}

func (u *clientUsecase) Delete(ctx context.Context, agencyID uuid.UUID, clientID uuid.UUID) error {
	return u.repo.Delete(ctx, clientID, agencyID)
}

const suffixChars = "abcdefghijklmnopqrstuvwxyz0123456789"

func randomSuffix(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = suffixChars[rand.Intn(len(suffixChars))]
	}
	return string(b)
}
