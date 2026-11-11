package application

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

var ErrProfileNotFound = errors.New("advertising profile not found")
var ErrCampaignNotFound = errors.New("advertising campaign not found")
var ErrCampaignHasOrders = errors.New("la campaña tiene pedidos activos o pausados")

type ValidationError struct {
	Field   string
	Message string
}

func (err ValidationError) Error() string { return err.Field + ": " + err.Message }

type Repository interface {
	ProfileMaturity(context.Context, string, string) (int, error)
	ActiveCampaigns(context.Context) ([]domain.Campaign, error)
}

type AdminRepository interface {
	ListCampaigns(context.Context) ([]domain.Campaign, error)
	CreateCampaign(context.Context, domain.Campaign, string) (domain.Campaign, error)
	UpdateCampaign(context.Context, string, domain.Campaign) (domain.Campaign, error)
	ArchiveCampaign(context.Context, string) error
	DeleteCampaign(context.Context, string) error
	CreateAsset(context.Context, string, string, int64) (string, error)
	TargetExists(context.Context, domain.Target) (bool, error)
}

type AdminService struct{ repository AdminRepository }

func NewAdminService(repository AdminRepository) AdminService {
	return AdminService{repository: repository}
}
func (service AdminService) List(ctx context.Context) ([]domain.Campaign, error) {
	return service.repository.ListCampaigns(ctx)
}
func (service AdminService) Create(ctx context.Context, campaign domain.Campaign, actorID string) (domain.Campaign, error) {
	campaign, err := normalizeCampaign(campaign)
	if err != nil {
		return domain.Campaign{}, err
	}
	if err := service.validateContentTargets(ctx, campaign); err != nil {
		return domain.Campaign{}, err
	}
	return service.repository.CreateCampaign(ctx, campaign, actorID)
}
func (service AdminService) Update(ctx context.Context, id string, campaign domain.Campaign) (domain.Campaign, error) {
	campaign, err := normalizeCampaign(campaign)
	if err != nil {
		return domain.Campaign{}, err
	}
	if err := service.validateContentTargets(ctx, campaign); err != nil {
		return domain.Campaign{}, err
	}
	return service.repository.UpdateCampaign(ctx, id, campaign)
}
func (service AdminService) Archive(ctx context.Context, id string) error {
	return service.repository.ArchiveCampaign(ctx, id)
}
func (service AdminService) Delete(ctx context.Context, id string) error {
	return service.repository.DeleteCampaign(ctx, id)
}
func (service AdminService) RegisterAsset(ctx context.Context, objectKey, mediaType string, size int64) (string, error) {
	return service.repository.CreateAsset(ctx, objectKey, mediaType, size)
}

func normalizeCampaign(campaign domain.Campaign) (domain.Campaign, error) {
	if campaign.Timezone == "" {
		campaign.Timezone = "America/Lima"
	}
	campaign.HeightFraction = campaign.EffectiveHeightFraction()
	return campaign, ValidateCampaign(campaign)
}

func (service AdminService) validateContentTargets(ctx context.Context, campaign domain.Campaign) error {
	for _, target := range campaign.Targets {
		if target.Type == domain.TargetGlobal || target.Type == domain.TargetSection {
			continue
		}
		exists, err := service.repository.TargetExists(ctx, target)
		if err != nil {
			return err
		}
		if !exists {
			return ValidationError{"targets", "el contenido seleccionado ya no existe"}
		}
	}
	return nil
}

type Service struct {
	repository Repository
	now        func() time.Time
}

func NewService(repository Repository, clocks ...func() time.Time) Service {
	now := time.Now
	if len(clocks) > 0 && clocks[0] != nil {
		now = clocks[0]
	}
	return Service{repository: repository, now: now}
}

func (service Service) Active(ctx context.Context, customerRef, profileID string, placement domain.Placement, content domain.Context) (*domain.Campaign, error) {
	maturity, err := service.repository.ProfileMaturity(ctx, customerRef, profileID)
	if err != nil {
		return nil, err
	}
	campaigns, err := service.repository.ActiveCampaigns(ctx)
	if err != nil {
		return nil, err
	}
	now := service.now()
	var selected *domain.Campaign
	for index := range campaigns {
		candidate := &campaigns[index]
		if !candidate.Matches(now, placement, maturity) || candidate.Specificity(content) < 0 {
			continue
		}
		if selected == nil || better(*candidate, *selected, content) {
			selected = candidate
		}
	}
	return selected, nil
}

func better(left, right domain.Campaign, content domain.Context) bool {
	if left.Specificity(content) != right.Specificity(content) {
		return left.Specificity(content) > right.Specificity(content)
	}
	if left.Priority != right.Priority {
		return left.Priority > right.Priority
	}
	return left.ID < right.ID
}

func ValidateCampaign(campaign domain.Campaign) error {
	if strings.TrimSpace(campaign.Name) == "" {
		return ValidationError{"name", "es obligatorio"}
	}
	if campaign.AssetID == "" {
		return ValidationError{"asset_id", "carga un banner antes de guardar"}
	}
	height := campaign.EffectiveHeightFraction()
	if math.IsNaN(height) || math.IsInf(height, 0) || height < 0.08 || height > 0.25 {
		return ValidationError{"height_fraction", "debe ocupar entre 8 % y 25 % de la pantalla"}
	}
	if campaign.DisplaySeconds < 3 || campaign.DisplaySeconds > 3600 {
		return ValidationError{"display_seconds", "debe estar entre 3 segundos y 1 hora"}
	}
	if campaign.RepeatAfterSeconds < 60 || campaign.RepeatAfterSeconds > 86400 {
		return ValidationError{"repeat_after_seconds", "debe estar entre 1 minuto y 24 horas"}
	}
	if len(campaign.Placements) == 0 {
		return ValidationError{"placements", "elige dónde se mostrará la campaña"}
	}
	if campaign.Published && slices.Contains(campaign.Placements, domain.PlacementPlayback) && campaign.DisplaySeconds > 30 {
		return ValidationError{"display_seconds", "reproducción permite de 3 a 30 segundos; ajusta la duración antes de publicar"}
	}
	for _, placement := range campaign.Placements {
		if placement != domain.PlacementCatalog && placement != domain.PlacementPlayback {
			return ValidationError{"placements", "incluye una ubicación no válida"}
		}
	}
	if len(campaign.Targets) == 0 {
		return ValidationError{"targets", "elige al menos un destino"}
	}
	for _, target := range campaign.Targets {
		if err := validateTarget(target); err != nil {
			return err
		}
	}
	if !slices.Contains([]int{0, 7, 13, 16, 18}, campaign.MaturityLevel) {
		return ValidationError{"maturity_level", "no es válido"}
	}
	if !campaign.StartsAt.IsZero() && !campaign.EndsAt.IsZero() && !campaign.EndsAt.After(campaign.StartsAt) {
		return ValidationError{"ends_at", "debe ser posterior al inicio"}
	}
	if _, err := time.LoadLocation(campaign.Timezone); err != nil {
		return ValidationError{"timezone", "no es válida"}
	}
	if campaign.DailyStartMinute < 0 || campaign.DailyEndMinute > 1440 || campaign.DailyEndMinute <= campaign.DailyStartMinute {
		return ValidationError{"daily_end_minute", "debe ser posterior a la hora de inicio"}
	}
	for _, day := range campaign.ActiveDays {
		if day < time.Sunday || day > time.Saturday {
			return ValidationError{"active_days", "incluye un día no válido"}
		}
	}
	return nil
}

func validateTarget(target domain.Target) error {
	switch target.Type {
	case domain.TargetGlobal:
		if target.ID == "" && target.Section == "" {
			return nil
		}
	case domain.TargetSection:
		if target.ID == "" && slices.Contains([]string{"HOME", "MOVIES", "SERIES", "CHANNELS", "MY_LIST"}, target.Section) {
			return nil
		}
	case domain.TargetChannel, domain.TargetMovie, domain.TargetSeries, domain.TargetSeason, domain.TargetEpisode:
		if target.ID != "" && target.Section == "" {
			return nil
		}
	}
	return ValidationError{"targets", "incluye un destino no válido"}
}
