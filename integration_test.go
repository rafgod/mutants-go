package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rafgod/mutants-go/internal/app"
	"github.com/rafgod/mutants-go/internal/dto"
)

// Tests migrados del proyecto Java original (MutantProjectApplicationTests).
// Comparten estado en memoria para replicar el runner ordenado de HackerRank.

func TestMutantsAPI(t *testing.T) {
	application := app.NewApplication()
	server := httptest.NewServer(application.Handler)
	t.Cleanup(server.Close)

	client := server.Client()

	t.Run("01_consultMutantDNA", func(t *testing.T) {
		body := `{"dna": ["ATGCGA","CAGTGC","TTATGT","AGAAGG","CCCCTA","TCACTG"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("02_consultHumanDNA", func(t *testing.T) {
		body := `{"dna": ["ATGCGA","CAGTGC","TTATTT","AGACGG","GCGTCA","TCACTG"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("03_consultBadFormedDNA", func(t *testing.T) {
		body := `{"dna": ["ATGC","CAGT","TTATTT","AGACGG","GCGTCA","TCACTG"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("04_consultBadFormedDNA_2", func(t *testing.T) {
		body := `{"dna": ["HHGFFH","YYTTDY","TTATTT","AGACGG","GCGTCA","TCACTG"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("05_consultBadFormedDNA_3", func(t *testing.T) {
		body := `{"dna": ["ATGCGA","CAGTGC","TTATTT","AGACGG","GCGTCA"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("06_consultMutantDNA_2", func(t *testing.T) {
		body := `{"dna": ["ATGCGA","CAGTGC","TTATGT","AGAAGG","GGGGTA","TCACTG"]}`
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mutant", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("07_consultStats", func(t *testing.T) {
		resp, err := client.Get(server.URL + "/stats")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var stats dto.StatsResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&stats))

		assert.Equal(t, 2, stats.CountMutantDNA)
		assert.Equal(t, 1, stats.CountHumanDNA)
		assert.Equal(t, 2.0, stats.Ratio)
	})
}
