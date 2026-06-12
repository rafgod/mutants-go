package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rafgod/mutants-go/internal/dto"
	"github.com/rafgod/mutants-go/internal/validator"
)

func TestValidateMutantRequest(t *testing.T) {
	t.Parallel()

	v := validator.NewRequestValidator()

	valid := dto.MutantRequest{
		DNA: []string{
			"ATGCGA", "CAGTGC", "TTATGT", "AGAAGG", "CCCCTA", "TCACTG",
		},
	}

	assert.True(t, v.ValidateMutantRequest(valid))
	assert.False(t, v.ValidateMutantRequest(dto.MutantRequest{}))
	assert.False(t, v.ValidateMutantRequest(dto.MutantRequest{DNA: []string{}}))
	assert.False(t, v.ValidateMutantRequest(dto.MutantRequest{
		DNA: []string{"ATGC", "CAGT", "TTATTT", "AGACGG", "GCGTCA", "TCACTG"},
	}))
	assert.False(t, v.ValidateMutantRequest(dto.MutantRequest{
		DNA: []string{"HHGFFH", "YYTTDY", "TTATTT", "AGACGG", "GCGTCA", "TCACTG"},
	}))
	assert.False(t, v.ValidateMutantRequest(dto.MutantRequest{
		DNA: []string{"ATGCGA", "CAGTGC", "TTATTT", "AGACGG", "GCGTCA"},
	}))
}
