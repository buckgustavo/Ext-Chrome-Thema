package repositories

import "chrome-theme-extension/internal/domain/entities"

type ThemeRepository interface {
	GetAll() ([]*entities.Theme, error)
	GetByID(id string) (*entities.Theme, error)
	Save(theme *entities.Theme) error
	Delete(id string) error
}

type PreferencesRepository interface {
	Get() (*entities.UserPreferences, error)
	Save(prefs *entities.UserPreferences) error
}
