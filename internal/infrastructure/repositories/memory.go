package repositories

import (
	"errors"
	"sync"
	"time"

	"chrome-theme-extension/internal/domain/entities"
)

type InMemoryThemeRepository struct {
	mu     sync.RWMutex
	themes map[string]*entities.Theme
}

func NewInMemoryThemeRepository() *InMemoryThemeRepository {
	r := &InMemoryThemeRepository{themes: make(map[string]*entities.Theme)}
	r.seed()
	return r
}

func (r *InMemoryThemeRepository) seed() {
	defaults := []*entities.Theme{
		{
			ID: "1", Name: "Escuro Profissional",
			FrameColor: "#1a1a2e", TabColor: "#16213e", ActiveTabColor: "#0f3460",
			ToolbarColor: "#1a1a2e", BackgroundColor: "#0d0d0d", TextColor: "#e0e0e0",
			AccentColor: "#e94560", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
		{
			ID: "2", Name: "Oceano Sereno",
			FrameColor: "#0077b6", TabColor: "#023e8a", ActiveTabColor: "#48cae4",
			ToolbarColor: "#0077b6", BackgroundColor: "#caf0f8", TextColor: "#03045e",
			AccentColor: "#00b4d8", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
		{
			ID: "3", Name: "Floresta Nórdica",
			FrameColor: "#2d6a4f", TabColor: "#1b4332", ActiveTabColor: "#52b788",
			ToolbarColor: "#2d6a4f", BackgroundColor: "#d8f3dc", TextColor: "#081c15",
			AccentColor: "#74c69d", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
		{
			ID: "4", Name: "Pôr do Sol",
			FrameColor: "#e85d04", TabColor: "#9d0208", ActiveTabColor: "#ffba08",
			ToolbarColor: "#e85d04", BackgroundColor: "#fff3b0", TextColor: "#370617",
			AccentColor: "#f48c06", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
	}
	for _, t := range defaults {
		r.themes[t.ID] = t
	}
}

func (r *InMemoryThemeRepository) GetAll() ([]*entities.Theme, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entities.Theme, 0, len(r.themes))
	for _, t := range r.themes {
		list = append(list, t)
	}
	return list, nil
}

func (r *InMemoryThemeRepository) GetByID(id string) (*entities.Theme, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.themes[id]
	if !ok {
		return nil, errors.New("tema não encontrado")
	}
	return t, nil
}

func (r *InMemoryThemeRepository) Save(theme *entities.Theme) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.themes[theme.ID] = theme
	return nil
}

func (r *InMemoryThemeRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.themes[id]; !ok {
		return errors.New("tema não encontrado")
	}
	delete(r.themes, id)
	return nil
}

type InMemoryPreferencesRepository struct {
	mu    sync.RWMutex
	prefs *entities.UserPreferences
}

func NewInMemoryPreferencesRepository() *InMemoryPreferencesRepository {
	return &InMemoryPreferencesRepository{
		prefs: &entities.UserPreferences{
			ActiveThemeID: "1",
			NightLight: entities.NightLightConfig{
				Enabled:      false,
				AutoMode:     true,
				StartHour:    21,
				EndHour:      7,
				Intensity:    50,
				OverlayColor: "#FF6B00",
			},
		},
	}
}

func (r *InMemoryPreferencesRepository) Get() (*entities.UserPreferences, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.prefs, nil
}

func (r *InMemoryPreferencesRepository) Save(prefs *entities.UserPreferences) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prefs = prefs
	return nil
}
