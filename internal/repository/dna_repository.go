package repository

import "github.com/rafgod/mutants-go/internal/model"

type DNARepository interface {
	FindByDNASequence(sequence string) (*model.DNA, bool)
	FindAllByIsMutant(isMutant bool) []model.DNA
	Save(dna model.DNA) error
}
