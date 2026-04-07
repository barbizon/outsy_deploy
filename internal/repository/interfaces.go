package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
)

type SpotRepository interface {
	Create(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error)
	Update(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error
	UpdateStatus(ctx context.Context, id uuid.UUID, active bool) error
	UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error)
	FindByPhoneAndEmail(ctx context.Context, phone, email string) (*model.Spot, error)
	FindByOwner(ctx context.Context, ownerID uuid.UUID, archived bool) ([]model.Spot, error)
	FindNearby(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error)
	List(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error)
	DeactivateSiblings(ctx context.Context, spotID uuid.UUID) error
	Archive(ctx context.Context, spotID uuid.UUID) error
}

type PersonRepository interface {
	Create(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error)
	Update(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error)
	FindByPhoneHashAndEmail(ctx context.Context, phoneHash, email string) (*model.Person, error)
	List(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error)
	SetLocked(ctx context.Context, id uuid.UUID, locked bool) error
}

type SignalRepository interface {
	Create(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error)
	FindBySpot(ctx context.Context, spotID uuid.UUID) ([]model.SignalListItem, error)
	Cancel(ctx context.Context, signalID uuid.UUID, ownerID *uuid.UUID) error
	FindByPerson(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error)
}

type SignalHistoryRepository interface {
	MoveToHistory(ctx context.Context) (int64, error)
	List(ctx context.Context, filter model.SignalHistoryFilter) ([]model.SignalHistoryItem, int, error)
	ListOlderThan(ctx context.Context, olderThanDays int) ([]model.SignalHistoryItem, error)
	CleanHistory(ctx context.Context, olderThanDays int) (int64, error)
}

type RatingRepository interface {
	Create(ctx context.Context, req model.CreateRatingRequest) (uuid.UUID, error)
	Delete(ctx context.Context, id uuid.UUID, ownerID *uuid.UUID) error
	List(ctx context.Context, filter model.RatingFilter) ([]model.RatingListItem, int, error)
	GetSpotSummary(ctx context.Context, spotID uuid.UUID) (*model.SpotRatingSummary, error)
}

type FavoriteRepository interface {
	Add(ctx context.Context, req model.AddFavoriteRequest) (uuid.UUID, error)
	Remove(ctx context.Context, personID, spotID uuid.UUID) error
	List(ctx context.Context, filter model.FavoriteFilter) ([]model.FavoriteItem, int, error)
}

type AdminUserRepository interface {
	FindByEmail(ctx context.Context, email string) (*model.AdminUser, string, error)
	CreateSession(ctx context.Context, userID string, token string, expiresAt time.Time) error
	FindSession(ctx context.Context, token string) (*model.AdminUser, error)
	DeleteSession(ctx context.Context, token string) error
	CleanExpiredSessions(ctx context.Context) (int64, error)
}

type AppTokenRepository interface {
	SetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID, codeHash string, expiresAt time.Time) error
	GetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) (hash string, expiresAt time.Time, err error)
	ClearVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) error
	CreateAppToken(ctx context.Context, token, entityType string, entityID uuid.UUID) error
	FindByAppToken(ctx context.Context, token string) (entityType string, entityID uuid.UUID, err error)
	DeleteAppToken(ctx context.Context, token string) error
	ActivateSpot(ctx context.Context, spotID uuid.UUID) error
}
