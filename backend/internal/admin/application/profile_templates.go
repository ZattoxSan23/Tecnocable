package application

import (
	"context"
	"errors"
	"strings"

	"tecnocable-go/backend/internal/admin/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

var ErrProfileTemplateNotFound = errors.New("profile template not found")

type ProfileTemplateRepository interface {
	ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error)
	SaveTemplate(context.Context, profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error)
	UpdateTemplate(context.Context, profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error)
}

type ProfileTemplate struct {
	ID            string                      `json:"id"`
	Slug          string                      `json:"slug"`
	Name          string                      `json:"name"`
	ProfileType   profiledomain.ProfileType   `json:"profile_type"`
	MaturityLevel profiledomain.MaturityLevel `json:"maturity_level"`
	AvatarKey     string                      `json:"avatar_key"`
	DisplayOrder  int                         `json:"display_order"`
	Enabled       bool                        `json:"enabled"`
}

type CreateProfileTemplateCommand struct {
	Slug          string                      `json:"slug"`
	Name          string                      `json:"name"`
	ProfileType   profiledomain.ProfileType   `json:"profile_type"`
	MaturityLevel profiledomain.MaturityLevel `json:"maturity_level"`
	AvatarKey     string                      `json:"avatar_key"`
	DisplayOrder  int                         `json:"display_order"`
	Enabled       *bool                       `json:"enabled"`
}

type UpdateProfileTemplateCommand struct {
	Slug          *string                      `json:"slug"`
	Name          *string                      `json:"name"`
	ProfileType   *profiledomain.ProfileType   `json:"profile_type"`
	MaturityLevel *profiledomain.MaturityLevel `json:"maturity_level"`
	AvatarKey     *string                      `json:"avatar_key"`
	DisplayOrder  *int                         `json:"display_order"`
	Enabled       *bool                        `json:"enabled"`
}

func (service Service) WithProfileTemplates(repository ProfileTemplateRepository) Service {
	service.templates = repository
	return service
}

func (service Service) ListProfileTemplates(ctx context.Context, actor Actor) ([]ProfileTemplate, error) {
	if !actor.Role.Allows(domain.PermissionManageProfileTemplates) {
		return nil, ErrForbidden
	}
	if service.templates == nil {
		return nil, errors.New("profile templates unavailable")
	}
	templates, err := service.templates.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]ProfileTemplate, 0, len(templates))
	for _, template := range templates {
		items = append(items, profileTemplateDTO(template))
	}
	return items, nil
}

func (service Service) CreateProfileTemplate(ctx context.Context, actor Actor, command CreateProfileTemplateCommand) (ProfileTemplate, error) {
	if !actor.Role.Allows(domain.PermissionManageProfileTemplates) {
		return ProfileTemplate{}, ErrForbidden
	}
	enabled := true
	if command.Enabled != nil {
		enabled = *command.Enabled
	}
	template, err := profiledomain.NewProfileTemplate("", strings.TrimSpace(command.Slug), strings.TrimSpace(command.Name), command.ProfileType, command.MaturityLevel, command.AvatarKey, command.DisplayOrder, enabled)
	if err != nil {
		return ProfileTemplate{}, err
	}
	if service.templates == nil {
		return ProfileTemplate{}, errors.New("profile templates unavailable")
	}
	template, err = service.templates.SaveTemplate(ctx, template)
	if err != nil {
		return ProfileTemplate{}, err
	}
	if err := service.auditProfileTemplate(ctx, actor, "PROFILE_TEMPLATE_CREATED", template); err != nil {
		return ProfileTemplate{}, err
	}
	return profileTemplateDTO(template), nil
}

func (service Service) UpdateProfileTemplate(ctx context.Context, actor Actor, id string, command UpdateProfileTemplateCommand) (ProfileTemplate, error) {
	if !actor.Role.Allows(domain.PermissionManageProfileTemplates) {
		return ProfileTemplate{}, ErrForbidden
	}
	if service.templates == nil {
		return ProfileTemplate{}, errors.New("profile templates unavailable")
	}
	templates, err := service.templates.ListTemplates(ctx)
	if err != nil {
		return ProfileTemplate{}, err
	}
	var template profiledomain.ProfileTemplate
	for _, item := range templates {
		if item.ID == id {
			template = item
			break
		}
	}
	if template.ID == "" {
		return ProfileTemplate{}, ErrProfileTemplateNotFound
	}
	if command.Slug != nil {
		template.Slug = strings.TrimSpace(*command.Slug)
	}
	if command.Name != nil {
		template.Name = strings.TrimSpace(*command.Name)
	}
	if command.ProfileType != nil {
		template.Type = *command.ProfileType
	}
	if command.MaturityLevel != nil {
		template.MaturityLevel = *command.MaturityLevel
	}
	if command.AvatarKey != nil {
		template.AvatarKey = *command.AvatarKey
	}
	if command.DisplayOrder != nil {
		template.DisplayOrder = *command.DisplayOrder
	}
	if command.Enabled != nil {
		template.Enabled = *command.Enabled
	}
	template, err = profiledomain.NewProfileTemplate(template.ID, template.Slug, template.Name, template.Type, template.MaturityLevel, template.AvatarKey, template.DisplayOrder, template.Enabled)
	if err != nil {
		return ProfileTemplate{}, err
	}
	template, err = service.templates.UpdateTemplate(ctx, template)
	if err != nil {
		return ProfileTemplate{}, err
	}
	if err := service.auditProfileTemplate(ctx, actor, "PROFILE_TEMPLATE_UPDATED", template); err != nil {
		return ProfileTemplate{}, err
	}
	return profileTemplateDTO(template), nil
}

func (service Service) auditProfileTemplate(ctx context.Context, actor Actor, action string, template profiledomain.ProfileTemplate) error {
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: action, EntityType: "PROFILE_TEMPLATE", EntityID: template.ID, RequestID: actor.RequestID, Metadata: map[string]any{"profile_type": template.Type, "maturity_level": template.MaturityLevel, "enabled": template.Enabled}})
}

func profileTemplateDTO(template profiledomain.ProfileTemplate) ProfileTemplate {
	return ProfileTemplate{ID: template.ID, Slug: template.Slug, Name: template.Name, ProfileType: template.Type, MaturityLevel: template.MaturityLevel, AvatarKey: template.AvatarKey, DisplayOrder: template.DisplayOrder, Enabled: template.Enabled}
}
