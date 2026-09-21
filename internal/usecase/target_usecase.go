package usecase

import (
	"context"
	"goaconly/internal/domain"

	"github.com/google/uuid"
)

// Методы Create, GetByID, List, Update, Delete
type TargetUsecase interface {
	Create(ctx context.Context, agencyID, clientID, createdByUserID uuid.UUID, url, keyword string, intervalMinutes int) (domain.Target, error)
	GetByID(ctx context.Context, agencyID uuid.UUID, targetID int64) (domain.Target, error)
	List(ctx context.Context, agencyID uuid.UUID, clientID *uuid.UUID, limit, offset int) ([]domain.Target, int, error)
	Update(ctx context.Context, agencyID uuid.UUID, targetID int64, url string, keyword string, intervalMinutes int) (domain.Target, error)
	Delete(ctx context.Context, agencyID uuid.UUID, targetID int64) error
}

// targetUsecase — приватная реализация интерфейса TargetUsecase.
type targetUsecase struct {
	repo TargetRepository
}

func NewTargetUsecase(repo TargetRepository) TargetUsecase {
	return &targetUsecase{repo: repo}
}

// GetByID: владение теперь проверяет сам repository на уровне SQL (WHERE user_id = ...).
// Дополнительная проверка в Go здесь не нужна — если бы target принадлежал
// другому юзеру, repo.GetByID сам вернул бы ErrTargetNotFound, до попадания сюда.
func (u *targetUsecase) GetByID(ctx context.Context, userID uuid.UUID, targetID int64) (domain.Target, error) {
	return u.repo.GetByID(ctx, targetID, userID)
}

func (u *targetUsecase) List(ctx context.Context, agencyID uuid.UUID, clientID *uuid.UUID, limit, offset int) ([]domain.Target, int, error) {
	return u.repo.List(ctx, agencyID, clientID, limit, offset)
}

func (u *targetUsecase) Update(ctx context.Context, userID uuid.UUID, targetID int64, url string, keyword string, intervalMinutes int) (domain.Target, error) {
	if intervalMinutes < 1 || intervalMinutes > 1440 {
		return domain.Target{}, domain.ErrInvalidInterval
	}

	// GetByID здесь нужен не для проверки владения (это теперь делает SQL),
	// а чтобы получить текущие значения полей, которые Update не трогает явно
	// (например, если позже добавишь IsActive — не хочешь его затереть).
	existing, err := u.repo.GetByID(ctx, targetID, userID)
	if err != nil {
		return domain.Target{}, err
	}

	existing.URL = url
	existing.KeywordToFind = keyword
	existing.CheckInterval = domain.CheckInterval(intervalMinutes)

	return u.repo.Update(ctx, existing, userID)
}

// Delete: прямой вызов с фильтром по userID в SQL — отдельный GetByID здесь
// избыточен, в отличие от Update: Delete ничего не читает, значит ему нечего
// "сохранять" из существующей записи. Если repo.Delete вернёт 0 affected rows —
// вернёт ErrTargetNotFound сам.
func (u *targetUsecase) Delete(ctx context.Context, userID uuid.UUID, targetID int64) error {
	return u.repo.Delete(ctx, targetID, userID)
}

func (u *targetUsecase) Create(ctx context.Context, agencyID, clientID, createdByUserID uuid.UUID, url string, keyword string, intervalMinutes int) (domain.Target, error) {
	if intervalMinutes < 1 || intervalMinutes > 1440 {
		return domain.Target{}, domain.ErrInvalidInterval
	}
	target := domain.Target{
		ClientID:        clientID,
		CreatedByUserID: createdByUserID,
		URL:             url,
		KeywordToFind:   keyword,
		CheckInterval:   domain.CheckInterval(intervalMinutes),
		IsActive:        true,
	}
	created, err := u.repo.Create(ctx, agencyID, target)
	if err != nil {
		return domain.Target{}, err
	}
	return created, nil
}
