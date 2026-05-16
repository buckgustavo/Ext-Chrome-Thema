package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"runtime"

	"chrome-theme-extension/internal/domain/usecases"
	"chrome-theme-extension/internal/infrastructure/handlers"
	infrarepos "chrome-theme-extension/internal/infrastructure/repositories"
)

func main() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	tmplGlob := filepath.Join(root, "web", "templates", "*.html")

	themeRepo := infrarepos.NewInMemoryThemeRepository()
	prefsRepo := infrarepos.NewInMemoryPreferencesRepository()
	uc := usecases.NewThemeUseCase(themeRepo, prefsRepo)

	tmpl, err := template.ParseGlob(tmplGlob)
	if err != nil {
		log.Fatalf("Erro ao carregar templates: %v", err)
	}

	h := handlers.NewThemeHandler(uc, tmpl)
	router := handlers.SetupRoutes(h)

	port := ":8080"
	fmt.Printf("Chrome Theme Studio rodando em http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, router))
}
