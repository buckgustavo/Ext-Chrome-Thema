package entities

import "time"

type Theme struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	FrameColor      string    `json:"frame_color"`
	TabColor        string    `json:"tab_color"`
	ActiveTabColor  string    `json:"active_tab_color"`
	ToolbarColor    string    `json:"toolbar_color"`
	BackgroundColor string    `json:"background_color"`
	TextColor       string    `json:"text_color"`
	AccentColor     string    `json:"accent_color"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type NightLightConfig struct {
	Enabled        bool   `json:"enabled"`
	AutoMode       bool   `json:"auto_mode"`
	StartHour      int    `json:"start_hour"`
	EndHour        int    `json:"end_hour"`
	Intensity      int    `json:"intensity"`
	OverlayColor   string `json:"overlay_color"`
}

type UserPreferences struct {
	ActiveThemeID  string           `json:"active_theme_id"`
	NightLight     NightLightConfig `json:"night_light"`
}
