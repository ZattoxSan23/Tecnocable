package application

import (
	"context"
	"testing"
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

func validCampaign() domain.Campaign {
	return domain.Campaign{
		Name:               "Campaña",
		AssetID:            "asset-1",
		Placements:         []domain.Placement{domain.PlacementCatalog},
		Targets:            []domain.Target{{Type: domain.TargetGlobal}},
		Timezone:           "America/Lima",
		DailyStartMinute:   0,
		DailyEndMinute:     1440,
		DisplaySeconds:     10,
		RepeatAfterSeconds: 60,
	}
}

func TestValidateCampaignAllowsBannerVisibleForOneHour(t *testing.T) {
	campaign := validCampaign()
	campaign.DisplaySeconds = 3600
	if err := ValidateCampaign(campaign); err != nil {
		t.Fatalf("ValidateCampaign() error = %v", err)
	}
}

func TestPlaybackDurationOnlyBlocksPublication(t *testing.T) {
	for _, placements := range [][]domain.Placement{{domain.PlacementPlayback}, {domain.PlacementCatalog, domain.PlacementPlayback}} {
		campaign := validCampaign()
		campaign.Placements = placements
		campaign.DisplaySeconds = 31
		if err := ValidateCampaign(campaign); err != nil {
			t.Fatalf("draft rejected: %v", err)
		}
		campaign.Published = true
		if got := ValidateCampaign(campaign); got == nil || got.Error() != "display_seconds: reproducción permite de 3 a 30 segundos; ajusta la duración antes de publicar" {
			t.Fatalf("published campaign error = %v", got)
		}
	}
}

func TestValidateCampaignAllowsTallerBannerAndRejectsOversizedHeight(t *testing.T) {
	campaign := validCampaign()
	campaign.HeightFraction = 200.0 / 1080.0
	if err := ValidateCampaign(campaign); err != nil {
		t.Fatalf("1920x200 banner rejected: %v", err)
	}
	campaign.HeightFraction = 0.30
	if err := ValidateCampaign(campaign); err == nil {
		t.Fatal("banner taller than 25% of TV must be rejected")
	}
	campaign.HeightFraction = 0
	if got := campaign.EffectiveHeightFraction(); got != 0.125 {
		t.Fatalf("existing campaign height = %v, want 0.125", got)
	}
}

func TestValidateCampaignExplainsVisibleDurationLimit(t *testing.T) {
	campaign := validCampaign()
	campaign.DisplaySeconds = 3601
	if got := ValidateCampaign(campaign); got == nil || got.Error() != "display_seconds: debe estar entre 3 segundos y 1 hora" {
		t.Fatalf("ValidateCampaign() error = %v", got)
	}
}

type adminRepositoryStub struct {
	created      domain.Campaign
	targetExists bool
	deletedID    string
}

func (stub *adminRepositoryStub) ListCampaigns(context.Context) ([]domain.Campaign, error) {
	return nil, nil
}
func (stub *adminRepositoryStub) CreateCampaign(_ context.Context, campaign domain.Campaign, _ string) (domain.Campaign, error) {
	stub.created = campaign
	return campaign, nil
}
func (stub *adminRepositoryStub) UpdateCampaign(context.Context, string, domain.Campaign) (domain.Campaign, error) {
	return domain.Campaign{}, nil
}
func (stub *adminRepositoryStub) ArchiveCampaign(context.Context, string) error { return nil }
func (stub *adminRepositoryStub) DeleteCampaign(_ context.Context, id string) error {
	stub.deletedID = id
	return nil
}
func (stub *adminRepositoryStub) CreateAsset(context.Context, string, string, int64) (string, error) {
	return "", nil
}
func (stub *adminRepositoryStub) TargetExists(context.Context, domain.Target) (bool, error) {
	return stub.targetExists, nil
}

func TestCreateDefaultsCampaignTimezoneToLima(t *testing.T) {
	repository := &adminRepositoryStub{targetExists: true}
	campaign := validCampaign()
	campaign.Timezone = ""
	if _, err := NewAdminService(repository).Create(context.Background(), campaign, "admin-1"); err != nil {
		t.Fatal(err)
	}
	if repository.created.Timezone != "America/Lima" {
		t.Fatalf("stored timezone = %q", repository.created.Timezone)
	}
}

func TestCreateRejectsContentTargetThatNoLongerExists(t *testing.T) {
	repository := &adminRepositoryStub{targetExists: false}
	campaign := validCampaign()
	campaign.Targets = []domain.Target{{Type: domain.TargetEpisode, ID: "episode-missing"}}
	if _, err := NewAdminService(repository).Create(context.Background(), campaign, "admin-1"); err == nil || err.Error() != "targets: el contenido seleccionado ya no existe" {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestDeleteCampaignPermanentlyUsesRepository(t *testing.T) {
	repository := &adminRepositoryStub{}
	if err := NewAdminService(repository).Delete(context.Background(), "campaign-1"); err != nil {
		t.Fatal(err)
	}
	if repository.deletedID != "campaign-1" {
		t.Fatalf("deleted campaign = %q", repository.deletedID)
	}
}

type repositoryStub struct {
	profileMaturity int
	campaigns       []domain.Campaign
}

func (stub repositoryStub) ProfileMaturity(context.Context, string, string) (int, error) {
	return stub.profileMaturity, nil
}
func (stub repositoryStub) ActiveCampaigns(context.Context) ([]domain.Campaign, error) {
	return stub.campaigns, nil
}

func TestActiveCampaignPrefersTargetSpecificityThenPriority(t *testing.T) {
	now := time.Date(2026, 9, 22, 1, 0, 0, 0, time.UTC)
	service := NewService(repositoryStub{profileMaturity: 18, campaigns: []domain.Campaign{
		{ID: "global", Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, Targets: []domain.Target{{Type: domain.TargetGlobal}}, Priority: 999, EndsAt: now.Add(time.Hour)},
		{ID: "series", Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, Targets: []domain.Target{{Type: domain.TargetSeries, ID: "series-1"}}, Priority: 0, EndsAt: now.Add(time.Hour)},
		{ID: "season", Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, Targets: []domain.Target{{Type: domain.TargetSeason, ID: "season-1"}}, Priority: 0, EndsAt: now.Add(time.Hour)},
	}}, func() time.Time { return now })

	result, err := service.Active(context.Background(), "customer-1", "profile-1", domain.PlacementPlayback, domain.Context{SeriesID: "series-1", SeasonID: "season-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.ID != "season" {
		t.Fatalf("got %#v", result)
	}
}
