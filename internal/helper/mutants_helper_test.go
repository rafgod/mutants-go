package helper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rafgod/mutants-go/internal/helper"
	"github.com/rafgod/mutants-go/internal/repository"
)

func TestDetectMutantDNA(t *testing.T) {
	t.Parallel()

	h := helper.NewMutantsHelper(repository.NewMemoryDNARepository())

	tests := []struct {
		name     string
		dna      []string
		isMutant bool
	}{
		{
			name: "mutante horizontal y vertical",
			dna: []string{
				"ATGCGA", "CAGTGC", "TTATGT", "AGAAGG", "CCCCTA", "TCACTG",
			},
			isMutant: true,
		},
		{
			name: "humano",
			dna: []string{
				"ATGCGA", "CAGTGC", "TTATTT", "AGACGG", "GCGTCA", "TCACTG",
			},
			isMutant: false,
		},
		{
			name: "mutante diagonal",
			dna: []string{
				"ATGCGA", "CAGTGC", "TTATGT", "AGAAGG", "GGGGTA", "TCACTG",
			},
			isMutant: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.isMutant, h.DetectMutantDNA(tt.dna))
		})
	}
}

func TestDNASequenceKey(t *testing.T) {
	t.Parallel()

	dna := []string{"ATGCGA", "CAGTGC"}
	assert.Equal(t, "ATGCGACAGTGC", helper.DNASequenceKey(dna))
}
