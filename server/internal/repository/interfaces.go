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
	UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error)
	// CanSee tells whether a person may see a spot (uuid.Nil: someone not signed in).
	CanSee(ctx context.Context, spotID, personID uuid.UUID) (bool, error)
	FindByOwner(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error)
	FindHistory(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error)
	FindNearby(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, currentPersonID *uuid.UUID) ([]model.SpotNearby, int, error)
	List(ctx context.Context, q string, state string, page, pageSize int, currentPersonID *uuid.UUID) ([]model.SpotListItem, int, error)
	SetHostNote(ctx context.Context, id uuid.UUID, note string) error
	DeactivateSiblings(ctx context.Context, spotID uuid.UUID) error
	Undrop(ctx context.Context, spotID uuid.UUID) error
	SetCircles(ctx context.Context, spotID uuid.UUID, circleIDs []uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	BulkDelete(ctx context.Context, ids []uuid.UUID) error
}

type PersonRepository interface {
	Create(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error)
	DeleteAccount(ctx context.Context, id uuid.UUID) ([]string, error)
	Update(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error)
	// FindByPhoneHash returns every person with the phone hash (legacy data may hold several).
	FindByPhoneHash(ctx context.Context, phoneHash string) ([]model.Person, error)
	// UpgradePhoneHash rewrites a legacy row to the normalized phone hash; the plaintext phone is only set when not protected.
	UpgradePhoneHash(ctx context.Context, id uuid.UUID, phone, phoneHash string) error
	List(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error)
	SetLocked(ctx context.Context, id uuid.UUID, locked bool) error
	SetConsent(ctx context.Context, id uuid.UUID, termsVersion int) error
	GetUserTypes(ctx context.Context) ([]model.UserType, error)
	CreateUserType(ctx context.Context, req model.CreateUserTypeRequest) error
	UpdateUserType(ctx context.Context, id int, req model.UpdateUserTypeRequest) error

	ListBusinessServices(ctx context.Context) ([]model.BusinessService, error)
	CreateBusinessService(ctx context.Context, req model.CreateBusinessServiceRequest) (int, error)
	UpdateBusinessService(ctx context.Context, id int, req model.UpdateBusinessServiceRequest) error
	DeleteBusinessService(ctx context.Context, id int) error

	ListUserServices(ctx context.Context, userID uuid.UUID) ([]model.UserService, error)
	ListUserServiceInstances(ctx context.Context, userID uuid.UUID) ([]model.UserServiceInstance, error)
	GetUserServiceInstance(ctx context.Context, userID, instanceID uuid.UUID) (*model.UserServiceInstance, error)
	CreateUserServiceInstance(ctx context.Context, userID uuid.UUID, req model.CreateUserServiceInstanceRequest) (uuid.UUID, error)
 
 UpdateUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID, req model.UpdateUserServiceInstanceRequest) error 
 DeleteUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID) error 
	UpsertUserService(ctx context.Context, userID uuid.UUID, serviceID int, req model.UpdateUserServiceRequest) error
}

type SignalRepository interface {
	Create(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error)
	FindBySpot(ctx context.Context, spotID uuid.UUID) ([]model.SignalListItem, error)
	CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
	Cancel(ctx context.Context, signalID uuid.UUID, ownerID *uuid.UUID) error
	FindByPerson(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error)
	ListLatest(ctx context.Context, spotID *uuid.UUID, state string, page, pageSize int) ([]model.SignalAdminItem, int, error)
	SetMessage(ctx context.Context, signalID, personID uuid.UUID, message string) error
}

type SignalHistoryRepository interface {
	MoveToHistory(ctx context.Context) (int64, error)
	List(ctx context.Context, filter model.SignalHistoryFilter) ([]model.SignalHistoryItem, int, error)
	ListPast(ctx context.Context, personID uuid.UUID, page, pageSize int) ([]model.SignalHistoryItem, int, error)
	ListOlderThan(ctx context.Context, olderThanDays int) ([]model.SignalHistoryItem, error)
	CleanHistory(ctx context.Context, olderThanDays int) (int64, error)
}

type RatingRepository interface {
	Create(ctx context.Context, req model.CreateRatingRequest) (uuid.UUID, error)
	Delete(ctx context.Context, id uuid.UUID, ownerID *uuid.UUID) error
	List(ctx context.Context, filter model.RatingFilter) ([]model.RatingListItem, int, error)
	GetSpotSummary(ctx context.Context, spotID uuid.UUID) (*model.SpotRatingSummary, error)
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
}

type CircleRepository interface {
	Create(ctx context.Context, ownerID uuid.UUID, req model.CreateCircleRequest) (uuid.UUID, error)
	Update(ctx context.Context, id uuid.UUID, ownerID uuid.UUID, req model.UpdateCircleRequest) error
	Delete(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Circle, error)
	ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]model.Circle, error)
	AddMember(ctx context.Context, circleID, personID uuid.UUID, ownerID uuid.UUID) error
	RemoveMember(ctx context.Context, circleID, personID uuid.UUID, ownerID uuid.UUID) error
	JoinByCode(ctx context.Context, code string, personID uuid.UUID) (*model.JoinedCircle, error)
	ListMembers(ctx context.Context, circleID uuid.UUID) ([]model.CircleMemberListItem, error)
	GetCirclesForSpot(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error)
	ListCirclesWithMember(ctx context.Context, ownerID, personID uuid.UUID) ([]uuid.UUID, error)
}

type FeedbackRepository interface {
	Create(ctx context.Context, userID uuid.UUID, req model.CreateFeedbackRequest) (uuid.UUID, error)
	List(ctx context.Context, page, pageSize int) (*model.PaginatedFeedback, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type MapCoverageRepository interface {
	RecordMissing(ctx context.Context, country, city string) error
	DeleteMissing(ctx context.Context, id uuid.UUID) error
	ListMissing(ctx context.Context) ([]model.MapMissingArea, error)
	ListSources(ctx context.Context) ([]model.MapSource, error)
	ListAppMaps(ctx context.Context) ([]model.MapSource, error)
	GetSource(ctx context.Context, id uuid.UUID) (*model.MapSource, error)
	CreateSource(ctx context.Context, req model.SaveMapSourceRequest) (*model.MapSource, error)
	AddBuild(ctx context.Context, b model.NewMapBuild) (*model.MapSource, error)
	MarkBuilding(ctx context.Context, id uuid.UUID) error
	FinishBuild(ctx context.Context, id uuid.UUID, sizeBytes int64, area []byte) error
	FailBuild(ctx context.Context, id uuid.UUID, reason string) error
	FailInterruptedBuilds(ctx context.Context) ([]string, error)
	UpdateSource(ctx context.Context, id uuid.UUID, req model.SaveMapSourceRequest) error
	DeleteSource(ctx context.Context, id uuid.UUID) error
}
