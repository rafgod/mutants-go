package repository

import (
	"sync"

	"github.com/rafgod/mutants-go/internal/model"
)

type MemoryDNARepository struct {
	mu    sync.RWMutex
	store map[string]model.DNA
}

func NewMemoryDNARepository() *MemoryDNARepository {
	return &MemoryDNARepository{
		store: make(map[string]model.DNA),
	}
}

func (r *MemoryDNARepository) FindByDNASequence(sequence string) (*model.DNA, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	dna, ok := r.store[sequence]
	if !ok {
		return nil, false
	}

	return &dna, true
}

func (r *MemoryDNARepository) FindAllByIsMutant(isMutant bool) []model.DNA {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]model.DNA, 0)
	for _, dna := range r.store {
		if dna.IsMutant == isMutant {
			result = append(result, dna)
		}
	}

	return result
}

func (r *MemoryDNARepository) Save(dna model.DNA) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[dna.DNASequence] = dna
	return nil
}
