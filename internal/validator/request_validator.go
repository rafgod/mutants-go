package validator

import (
	"regexp"
	"strings"

	"github.com/rafgod/mutants-go/internal/dto"
)

var dnaPattern = regexp.MustCompile(`(?i)^[ATCG]+$`)

type RequestValidator struct{}

func NewRequestValidator() *RequestValidator {
	return &RequestValidator{}
}

func (v *RequestValidator) ValidateMutantRequest(request dto.MutantRequest) bool {
	if request.DNA == nil || len(request.DNA) == 0 {
		return false
	}

	dnaString := strings.Join(request.DNA, "")
	if !dnaPattern.MatchString(strings.ToUpper(dnaString)) {
		return false
	}

	length := len(request.DNA)
	if length != 6 {
		return false
	}

	for _, row := range request.DNA {
		if len(row) != length {
			return false
		}
	}

	return true
}
