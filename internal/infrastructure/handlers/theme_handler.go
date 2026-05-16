package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"

	"chrome-theme-extension/internal/domain/entities"
	"chrome-theme-extension/internal/domain/usecases"
)

const maxBodyBytes = 1 << 20 // 1 MB

// projectRoot resolves the static dir relative to this source file,
// so the server works regardless of the working directory at startup.
var projectRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
}()

type ThemeHandler struct {
	uc   *usecases.ThemeUseCase
	tmpl *template.Template
}

func NewThemeHandler(uc *usecases.ThemeUseCase, tmpl *template.Template) *ThemeHandler {
	return &ThemeHandler{uc: uc, tmpl: tmpl}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"erro": msg})
}

// GET /  — renderiza o SPA
func (h *ThemeHandler) Index(w http.ResponseWriter, r *http.Request) {
	themes, err := h.uc.ListThemes()
	if err != nil {
		http.Error(w, "Erro interno", http.StatusInternalServerError)
		return
	}
	prefs, _ := h.uc.GetPreferences()
	data := map[string]any{
		"Themes": themes,
		"Prefs":  prefs,
	}
	h.tmpl.ExecuteTemplate(w, "index.html", data)
}

// GET /api/temas
func (h *ThemeHandler) ListThemes(w http.ResponseWriter, r *http.Request) {
	themes, err := h.uc.ListThemes()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, themes)
}

// POST /api/temas
func (h *ThemeHandler) CreateTheme(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var theme entities.Theme
	if err := json.NewDecoder(r.Body).Decode(&theme); err != nil {
		writeError(w, http.StatusBadRequest, "Corpo inválido")
		return
	}
	if err := h.uc.CreateTheme(&theme); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, theme)
}

// PUT /api/temas/{id}
func (h *ThemeHandler) UpdateTheme(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/temas/")
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var theme entities.Theme
	if err := json.NewDecoder(r.Body).Decode(&theme); err != nil {
		writeError(w, http.StatusBadRequest, "Corpo inválido")
		return
	}
	theme.ID = id
	if err := h.uc.UpdateTheme(&theme); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, theme)
}

// DELETE /api/temas/{id}
func (h *ThemeHandler) DeleteTheme(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/temas/")
	if err := h.uc.DeleteTheme(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "Tema removido com sucesso"})
}

// POST /api/temas/{id}/ativar
func (h *ThemeHandler) ActivateTheme(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/temas/")
	id := strings.TrimSuffix(path, "/ativar")
	if err := h.uc.ActivateTheme(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "Tema ativado", "id": id})
}

// GET /api/preferencias
func (h *ThemeHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	prefs, err := h.uc.GetPreferences()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, prefs)
}

// PUT /api/preferencias/luz-noturna
func (h *ThemeHandler) UpdateNightLight(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var cfg entities.NightLightConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "Corpo inválido")
		return
	}
	if err := h.uc.UpdateNightLight(cfg); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// SetupRoutes builds the mux and wraps every handler with the security middleware stack.
func SetupRoutes(h *ThemeHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", h.Index)

	mux.HandleFunc("/api/temas", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListThemes(w, r)
		case http.MethodPost:
			h.CreateTheme(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		}
	})

	mux.HandleFunc("/api/temas/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/ativar") && r.Method == http.MethodPost {
			h.ActivateTheme(w, r)
			return
		}
		switch r.Method {
		case http.MethodPut:
			h.UpdateTheme(w, r)
		case http.MethodDelete:
			h.DeleteTheme(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		}
	})

	mux.HandleFunc("/api/preferencias", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetPreferences(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		}
	})

	mux.HandleFunc("/api/preferencias/luz-noturna", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			h.UpdateNightLight(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		}
	})

	staticDir := filepath.Join(projectRoot, "web", "static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	return Chain(mux, SecurityHeaders, CORS, CSRF)
}
