package service

import (
	"github.com/rafgod/mutants-go/internal/helper"
	"github.com/rafgod/mutants-go/internal/repository"
)

type MutantsService struct {
	helper *helper.MutantsHelper
	repo   repository.DNARepository
}

func NewMutantsService(h *helper.MutantsHelper, repo repository.DNARepository) *MutantsService {
	return &MutantsService{helper: h, repo: repo}
}

func (s *MutantsService) IsMutant(dna []string) bool {
	dnaString := helper.DNASequenceKey(dna)

	if record, ok := s.repo.FindByDNASequence(dnaString); ok {
		return record.IsMutant
	}

	isMutant := s.helper.DetectMutantDNA(dna)
	s.helper.SaveDNA(isMutant, dnaString)
	return isMutant
}
