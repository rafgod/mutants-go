package service

import (
	"github.com/rafgod/mutants-go/internal/dto"
	"github.com/rafgod/mutants-go/internal/repository"
)

type StatsService struct {
	repo repository.DNARepository
}

func NewStatsService(repo repository.DNARepository) *StatsService {
	return &StatsService{repo: repo}
}

func (s *StatsService) GetMutantsStats() dto.StatsResponse {
	mutants := s.repo.FindAllByIsMutant(true)
	humans := s.repo.FindAllByIsMutant(false)

	res := dto.StatsResponse{
		CountMutantDNA: len(mutants),
		CountHumanDNA:  len(humans),
	}

	if res.CountHumanDNA != 0 {
		res.Ratio = float64(res.CountMutantDNA) / float64(res.CountHumanDNA)
	}

	return res
}
