package app

import (
	"net/http"

	"github.com/rafgod/mutants-go/internal/handler"
	"github.com/rafgod/mutants-go/internal/helper"
	"github.com/rafgod/mutants-go/internal/repository"
	"github.com/rafgod/mutants-go/internal/service"
	"github.com/rafgod/mutants-go/internal/validator"
)

type Application struct {
	Repo           repository.DNARepository
	MutantsService *service.MutantsService
	StatsService   *service.StatsService
	Handler        http.Handler
}

func NewApplication() *Application {
	repo := repository.NewMemoryDNARepository()
	mutantsHelper := helper.NewMutantsHelper(repo)
	requestValidator := validator.NewRequestValidator()
	mutantsService := service.NewMutantsService(mutantsHelper, repo)
	statsService := service.NewStatsService(repo)

	mux := http.NewServeMux()
	mux.Handle("/mutant", handler.NewMutantsHandler(mutantsService, requestValidator))
	mux.Handle("/stats", handler.NewStatsHandler(statsService))

	return &Application{
		Repo:           repo,
		MutantsService: mutantsService,
		StatsService:   statsService,
		Handler:        mux,
	}
}

func NewApplicationWithRepository(repo repository.DNARepository) *Application {
	mutantsHelper := helper.NewMutantsHelper(repo)
	requestValidator := validator.NewRequestValidator()
	mutantsService := service.NewMutantsService(mutantsHelper, repo)
	statsService := service.NewStatsService(repo)

	mux := http.NewServeMux()
	mux.Handle("/mutant", handler.NewMutantsHandler(mutantsService, requestValidator))
	mux.Handle("/stats", handler.NewStatsHandler(statsService))

	return &Application{
		Repo:           repo,
		MutantsService: mutantsService,
		StatsService:   statsService,
		Handler:        mux,
	}
}
