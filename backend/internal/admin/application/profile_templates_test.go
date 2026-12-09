package application

import (
	"context"
	"errors"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type templateRepositorySpy struct {
	templates []profiledomain.ProfileTemplate
	err       error
	writes    int
}

func (spy *templateRepositorySpy) ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error) {
	return spy.templates, spy.err
}
func (spy *templateRepositorySpy) SaveTemplate(_ context.Context, template profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	if spy.err != nil {
		return profiledomain.ProfileTemplate{}, spy.err
	}
	template.ID = "template-1"
	spy.templates = append(spy.templates, template)
	spy.writes++
	return template, nil
}
func (spy *templateRepositorySpy) UpdateTemplate(_ context.Context, template profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	if spy.err != nil {
		return profiledomain.ProfileTemplate{}, spy.err
	}
	spy.templates[0] = template
	spy.writes++
	return template, nil
}

func TestProfileTemplatesCreateListAndPartialUpdate(t *testing.T) {
	repository, templates := &repositorySpy{}, &templateRepositorySpy{}
	service := NewService(repository, metadataStub{}).WithProfileTemplates(templates)
	ctx, actor := context.Background(), Actor{ID: "super-1", Role: domain.RoleSuperAdmin, RequestID: "request-1"}
	created, err := service.CreateProfileTemplate(ctx, actor, CreateProfileTemplateCommand{Slug: "ninos", Name: " Niños ", ProfileType: profiledomain.ProfileKids, MaturityLevel: profiledomain.Maturity7, AvatarKey: "green", DisplayOrder: 2})
	if err != nil || created.ID != "template-1" || !created.Enabled || created.Name != "Niños" || templates.templates[0].MaturityLevel != profiledomain.Maturity7 {
		t.Fatalf("created=%+v err=%v", created, err)
	}
	name, enabled := "Familia", false
	updated, err := service.UpdateProfileTemplate(ctx, actor, created.ID, UpdateProfileTemplateCommand{Name: &name, Enabled: &enabled})
	if err != nil || updated.Name != name || updated.Enabled || updated.Slug != created.Slug || updated.MaturityLevel != created.MaturityLevel {
		t.Fatalf("updated=%+v err=%v", updated, err)
	}
	items, err := service.ListProfileTemplates(ctx, actor)
	if err != nil || len(items) != 1 || items[0].Enabled {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if len(repository.audits) != 2 || repository.audits[0].Action != "PROFILE_TEMPLATE_CREATED" || repository.audits[1].Action != "PROFILE_TEMPLATE_UPDATED" {
		t.Fatalf("audits=%+v", repository.audits)
	}
	for _, audit := range repository.audits {
		if audit.EntityType != "PROFILE_TEMPLATE" || audit.EntityID != created.ID || audit.RequestID != actor.RequestID || audit.AdminID != actor.ID {
			t.Fatalf("audit=%+v", audit)
		}
		for key := range audit.Metadata {
			if key != "profile_type" && key != "maturity_level" && key != "enabled" {
				t.Fatalf("unexpected audit field %q", key)
			}
		}
	}
}

func TestProfileTemplatesRequireSuperAdminForReadsAndWrites(t *testing.T) {
	for _, role := range []domain.Role{domain.RoleContentManager, domain.RoleSupport, "UNKNOWN"} {
		repository, templates := &repositorySpy{}, &templateRepositorySpy{}
		service, actor := NewService(repository, metadataStub{}).WithProfileTemplates(templates), Actor{Role: role}
		_, err := service.ListProfileTemplates(context.Background(), actor)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("list %s: %v", role, err)
		}
		_, err = service.CreateProfileTemplate(context.Background(), actor, CreateProfileTemplateCommand{})
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("create %s: %v", role, err)
		}
		_, err = service.UpdateProfileTemplate(context.Background(), actor, "template-1", UpdateProfileTemplateCommand{})
		if !errors.Is(err, ErrForbidden) || templates.writes != 0 || len(repository.audits) != 0 {
			t.Fatalf("update %s: %v writes=%d", role, err, templates.writes)
		}
	}
}

func TestProfileTemplateRejectsInvalidKidsMaturityOnCreateAndMergedUpdate(t *testing.T) {
	template, _ := profiledomain.NewProfileTemplate("template-1", "adultos", "Adultos", profiledomain.ProfileAdult, profiledomain.Maturity18, "cyan", 0, true)
	templates := &templateRepositorySpy{templates: []profiledomain.ProfileTemplate{template}}
	service, actor := NewService(&repositorySpy{}, metadataStub{}).WithProfileTemplates(templates), Actor{Role: domain.RoleSuperAdmin}
	_, err := service.CreateProfileTemplate(context.Background(), actor, CreateProfileTemplateCommand{Slug: "kids-18", Name: "Niños", ProfileType: profiledomain.ProfileKids, MaturityLevel: profiledomain.Maturity18, AvatarKey: "green"})
	if !errors.Is(err, profiledomain.ErrInvalidTemplate) {
		t.Fatalf("create: %v", err)
	}
	kids := profiledomain.ProfileKids
	_, err = service.UpdateProfileTemplate(context.Background(), actor, template.ID, UpdateProfileTemplateCommand{ProfileType: &kids})
	if !errors.Is(err, profiledomain.ErrInvalidTemplate) || templates.writes != 0 {
		t.Fatalf("update: %v writes=%d", err, templates.writes)
	}
}

func TestProfileTemplateUpdateMissingAndRepositoryErrors(t *testing.T) {
	templates := &templateRepositorySpy{}
	service, actor := NewService(&repositorySpy{}, metadataStub{}).WithProfileTemplates(templates), Actor{Role: domain.RoleSuperAdmin}
	_, err := service.UpdateProfileTemplate(context.Background(), actor, "missing", UpdateProfileTemplateCommand{})
	if !errors.Is(err, ErrProfileTemplateNotFound) {
		t.Fatalf("missing: %v", err)
	}
	templates.err = errors.New("unavailable")
	_, err = service.ListProfileTemplates(context.Background(), actor)
	if !errors.Is(err, templates.err) {
		t.Fatalf("list: %v", err)
	}
	_, err = service.UpdateProfileTemplate(context.Background(), actor, "template-1", UpdateProfileTemplateCommand{})
	if !errors.Is(err, templates.err) || templates.writes != 0 {
		t.Fatalf("update: %v", err)
	}
}
