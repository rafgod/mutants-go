package helper

import (
	"strings"

	"github.com/rafgod/mutants-go/internal/model"
	"github.com/rafgod/mutants-go/internal/repository"
)

const sequencesDNALength = 4

type MutantsHelper struct {
	repo repository.DNARepository
}

func NewMutantsHelper(repo repository.DNARepository) *MutantsHelper {
	return &MutantsHelper{repo: repo}
}

func DNASequenceKey(dna []string) string {
	return strings.Join(dna, "")
}

func (h *MutantsHelper) SaveDNA(isMutant bool, dnaString string) {
	_ = h.repo.Save(model.DNA{
		DNASequence: dnaString,
		IsMutant:    isMutant,
	})
}

func (h *MutantsHelper) DetectMutantDNA(dnaMutant []string) bool {
	wordList := make([]string, 0)

	h.checkHorizontal(dnaMutant, &wordList)
	if len(wordList) > 1 {
		return true
	}

	h.checkVertical(dnaMutant, &wordList)
	if len(wordList) > 1 {
		return true
	}

	h.checkDiagonalLeftToRight(dnaMutant, &wordList)
	if len(wordList) > 1 {
		return true
	}

	h.checkDiagonalRightToLeft(dnaMutant, &wordList)
	return len(wordList) > 1
}

func (h *MutantsHelper) checkHorizontal(dnaMutant []string, wordList *[]string) {
	dnaLen := len(dnaMutant)

	for x := 0; x < dnaLen; x++ {
		horizontal := strings.Builder{}
		for y := 0; y < dnaLen && horizontal.Len() < sequencesDNALength; y++ {
			if horizontal.Len() == 0 || horizontal.String()[horizontal.Len()-1] == dnaMutant[x][y] {
				_ = horizontal.WriteByte(dnaMutant[x][y])
			} else if horizontal.Len() < sequencesDNALength {
				horizontal.Reset()
			} else {
				break
			}
		}

		if horizontal.Len() >= sequencesDNALength {
			*wordList = append(*wordList, horizontal.String())
			if len(*wordList) > 1 {
				break
			}
		}
	}
}

func (h *MutantsHelper) checkVertical(dnaMutant []string, wordList *[]string) {
	dnaLen := len(dnaMutant)

	for x := 0; x < dnaLen; x++ {
		vertical := strings.Builder{}
		for y := 0; y < dnaLen && vertical.Len() < sequencesDNALength; y++ {
			if vertical.Len() == 0 || vertical.String()[vertical.Len()-1] == dnaMutant[y][x] {
				_ = vertical.WriteByte(dnaMutant[y][x])
			} else if vertical.Len() < sequencesDNALength {
				vertical.Reset()
			} else {
				break
			}
		}

		if vertical.Len() >= sequencesDNALength {
			*wordList = append(*wordList, vertical.String())
			if len(*wordList) > 1 {
				break
			}
		}
	}
}

func (h *MutantsHelper) checkDiagonalRightToLeft(dnaMutant []string, wordList *[]string) {
	dnaLen := len(dnaMutant)

	for yr := sequencesDNALength - 1; yr < dnaLen; yr++ {
		auxx := 0
		diagonalLeft := strings.Builder{}
		for dl := yr; dl >= 0; dl-- {
			if diagonalLeft.Len() == 0 || diagonalLeft.String()[diagonalLeft.Len()-1] == dnaMutant[auxx][dl] {
				_ = diagonalLeft.WriteByte(dnaMutant[auxx][dl])
			} else if diagonalLeft.Len() < sequencesDNALength {
				diagonalLeft.Reset()
			}
			if dl < sequencesDNALength && diagonalLeft.Len() == 0 {
				break
			}
			auxx++
		}
		if diagonalLeft.Len() >= sequencesDNALength {
			*wordList = append(*wordList, diagonalLeft.String())
			if len(*wordList) > 1 {
				break
			}
		}
	}

	for auxy := 1; auxy <= dnaLen-sequencesDNALength; auxy++ {
		diagonalLeft := strings.Builder{}
		for dl, z := dnaLen-1, auxy; dl >= 0 && z < dnaLen; dl, z = dl-1, z+1 {
			if diagonalLeft.Len() == 0 || diagonalLeft.String()[diagonalLeft.Len()-1] == dnaMutant[z][dl] {
				_ = diagonalLeft.WriteByte(dnaMutant[z][dl])
			} else if diagonalLeft.Len() < sequencesDNALength {
				diagonalLeft.Reset()
			}
		}
		if diagonalLeft.Len() >= sequencesDNALength {
			*wordList = append(*wordList, diagonalLeft.String())
			if len(*wordList) > 1 {
				break
			}
		}
	}
}

func (h *MutantsHelper) checkDiagonalLeftToRight(dnaMutant []string, wordList *[]string) {
	dnaLen := len(dnaMutant)

	for x := 0; x <= dnaLen-sequencesDNALength; x++ {
		diagonal := strings.Builder{}
		for dr := 0; dr < dnaLen && dr+x < dnaLen; dr++ {
			if diagonal.Len() == 0 || diagonal.String()[diagonal.Len()-1] == dnaMutant[dr+x][dr] {
				_ = diagonal.WriteByte(dnaMutant[dr+x][dr])
			} else if diagonal.Len() < sequencesDNALength {
				diagonal.Reset()
			} else {
				break
			}
		}
		if diagonal.Len() >= sequencesDNALength {
			*wordList = append(*wordList, diagonal.String())
		}
		if len(*wordList) > 1 {
			return
		}
	}

	for auxx := 1; auxx <= dnaLen-sequencesDNALength; auxx++ {
		diagonal := strings.Builder{}
		for dr := 0; dr+auxx < dnaLen; dr++ {
			if diagonal.Len() == 0 || diagonal.String()[diagonal.Len()-1] == dnaMutant[dr][dr+auxx] {
				_ = diagonal.WriteByte(dnaMutant[dr][dr+auxx])
			} else if diagonal.Len() < sequencesDNALength {
				diagonal.Reset()
			} else {
				break
			}
		}
		if diagonal.Len() >= sequencesDNALength {
			*wordList = append(*wordList, diagonal.String())
		}
		if len(*wordList) > 1 {
			return
		}
	}
}
