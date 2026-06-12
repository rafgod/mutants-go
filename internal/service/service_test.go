package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rafgod/mutants-go/internal/helper"
	"github.com/rafgod/mutants-go/internal/repository"
	"github.com/rafgod/mutants-go/internal/service"
)

func TestMutantsService_IsMutant(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryDNARepository()
	svc := service.NewMutantsService(helper.NewMutantsHelper(repo), repo)

	mutantDNA := []string{
		"ATGCGA", "CAGTGC", "TTATGT", "AGAAGG", "CCCCTA", "TCACTG",
	}
	humanDNA := []string{
		"ATGCGA", "CAGTGC", "TTATTT", "AGACGG", "GCGTCA", "TCACTG",
	}

	assert.True(t, svc.IsMutant(mutantDNA))
	assert.True(t, svc.IsMutant(mutantDNA), "debe retornar resultado cacheado")
	assert.False(t, svc.IsMutant(humanDNA))
}

func TestStatsService_GetMutantsStats(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryDNARepository()
	mutantsSvc := service.NewMutantsService(helper.NewMutantsHelper(repo), repo)
	statsSvc := service.NewStatsService(repo)

	mutantDNA := []string{
		"ATGCGA", "CAGTGC", "TTATGT", "AGAAGG", "CCCCTA", "TCACTG",
	}
	humanDNA := []string{
		"ATGCGA", "CAGTGC", "TTATTT", "AGACGG", "GCGTCA", "TCACTG",
	}

	require.True(t, mutantsSvc.IsMutant(mutantDNA))
	require.False(t, mutantsSvc.IsMutant(humanDNA))

	stats := statsSvc.GetMutantsStats()
	assert.Equal(t, 1, stats.CountMutantDNA)
	assert.Equal(t, 1, stats.CountHumanDNA)
	assert.Equal(t, 1.0, stats.Ratio)
}
