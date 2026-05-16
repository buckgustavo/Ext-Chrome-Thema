package usecases

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"chrome-theme-extension/internal/domain/entities"
	"chrome-theme-extension/internal/domain/repositories"

	"github.com/google/uuid"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validateTheme(t *entities.Theme) error {
	name := strings.TrimSpace(t.Name)
	if name == "" {
		return errors.New("nome do tema é obrigatório")
	}
	if len(name) > 100 {
		return errors.New("nome do tema deve ter no máximo 100 caracteres")
	}
	t.Name = name
	colors := map[string]string{
		"frame_color":       t.FrameColor,
		"tab_color":         t.TabColor,
		"active_tab_color":  t.ActiveTabColor,
		"toolbar_color":     t.ToolbarColor,
		"background_color":  t.BackgroundColor,
		"text_color":        t.TextColor,
		"accent_color":      t.AccentColor,
	}
	for field, val := range colors {
		if val != "" && !hexColor.MatchString(val) {
			return fmt.Errorf("%s deve ser uma cor hex válida (ex: #1a2b3c)", field)
		}
	}
	return nil
}

type ThemeUseCase struct {
	themeRepo repositories.ThemeRepository
	prefsRepo repositories.PreferencesRepository
}

func NewThemeUseCase(tr repositories.ThemeRepository, pr repositories.PreferencesRepository) *ThemeUseCase {
	return &ThemeUseCase{themeRepo: tr, prefsRepo: pr}
}

func (uc *ThemeUseCase) ListThemes() ([]*entities.Theme, error) {
	return uc.themeRepo.GetAll()
}

func (uc *ThemeUseCase) GetTheme(id string) (*entities.Theme, error) {
	if id == "" {
		return nil, errors.New("id não pode ser vazio")
	}
	return uc.themeRepo.GetByID(id)
}

func (uc *ThemeUseCase) CreateTheme(theme *entities.Theme) error {
	if err := validateTheme(theme); err != nil {
		return err
	}
	theme.ID = uuid.New().String()
	theme.CreatedAt = time.Now()
	theme.UpdatedAt = time.Now()
	return uc.themeRepo.Save(theme)
}

func (uc *ThemeUseCase) UpdateTheme(theme *entities.Theme) error {
	if theme.ID == "" {
		return errors.New("id do tema é obrigatório")
	}
	if err := validateTheme(theme); err != nil {
		return err
	}
	existing, err := uc.themeRepo.GetByID(theme.ID)
	if err != nil {
		return fmt.Errorf("tema não encontrado: %w", err)
	}
	theme.CreatedAt = existing.CreatedAt
	theme.UpdatedAt = time.Now()
	return uc.themeRepo.Save(theme)
}

func (uc *ThemeUseCase) DeleteTheme(id string) error {
	if id == "" {
		return errors.New("id não pode ser vazio")
	}
	return uc.themeRepo.Delete(id)
}

func (uc *ThemeUseCase) ActivateTheme(id string) error {
	_, err := uc.themeRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("tema não encontrado: %w", err)
	}
	prefs, err := uc.prefsRepo.Get()
	if err != nil {
		prefs = &entities.UserPreferences{}
	}
	prefs.ActiveThemeID = id
	return uc.prefsRepo.Save(prefs)
}

func (uc *ThemeUseCase) GetPreferences() (*entities.UserPreferences, error) {
	return uc.prefsRepo.Get()
}

func (uc *ThemeUseCase) UpdateNightLight(config entities.NightLightConfig) error {
	if config.StartHour < 0 || config.StartHour > 23 {
		return errors.New("start_hour deve estar entre 0 e 23")
	}
	if config.EndHour < 0 || config.EndHour > 23 {
		return errors.New("end_hour deve estar entre 0 e 23")
	}
	if config.Intensity < 0 || config.Intensity > 100 {
		return errors.New("intensity deve estar entre 0 e 100")
	}
	if config.OverlayColor != "" && !hexColor.MatchString(config.OverlayColor) {
		return errors.New("overlay_color deve ser uma cor hex válida (ex: #ff6b00)")
	}
	prefs, err := uc.prefsRepo.Get()
	if err != nil {
		prefs = &entities.UserPreferences{}
	}
	prefs.NightLight = config
	return uc.prefsRepo.Save(prefs)
}
