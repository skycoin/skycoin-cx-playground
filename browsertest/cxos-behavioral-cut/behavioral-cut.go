package cxosbehavioralcut

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// The naive candidate state projections under test, named after what they keep.
// The disk-only candidate claims a history is fully described by what TERM sees
// on disk, dropping the unsaved editor buffer. The full candidate keeps the
// disk view and the editor view.
const ProjectionDiskOnly = "disk-content-only"
const ProjectionDiskAndEditor = "disk-content-and-editor-view"

// OutcomeMatrix is the observation table: one row per history, one column per
// future, holding the stdout text of the real native replay of that combo.
type OutcomeMatrix struct {
	HistoryNames []string
	FutureNames  []string
	OutcomeTexts [][]string
}

// OutcomeFingerprint returns a short digest of one outcome text for reports.
func OutcomeFingerprint(outcomeText string) string {
	var digest [32]byte = sha256.Sum256([]byte(outcomeText))
	var fingerprintText string = ""
	for byteIndex := 0; byteIndex < 6; byteIndex++ {
		fingerprintText += fmt.Sprintf("%02x", digest[byteIndex])
	}
	return fingerprintText
}

// HistoryClassIndexes partitions the histories by identical outcome rows
// across all futures: two histories land in one class exactly when every
// future observes the same outcome for both. Classes get numbers in the
// first-seen order of the rows. The count is the Myhill-Nerode class count
// |C| of the grid.
func HistoryClassIndexes(outcomeMatrix OutcomeMatrix) []int {
	var historyCount int = len(outcomeMatrix.HistoryNames)
	var classIndexOfRow map[string]int = make(map[string]int)
	var classIndexes []int = make([]int, historyCount)
	for historyIndex := 0; historyIndex < historyCount; historyIndex++ {
		var rowKey string = OutcomeRowKey(outcomeMatrix, historyIndex, len(outcomeMatrix.FutureNames))
		var classIndex int
		var classFound bool
		classIndex, classFound = classIndexOfRow[rowKey]
		if !classFound {
			classIndex = len(classIndexOfRow)
			classIndexOfRow[rowKey] = classIndex
		}
		classIndexes[historyIndex] = classIndex
	}
	return classIndexes
}

// OutcomeRowKey builds the class key of one history over the first
// futureCount columns. A zero byte separates the outcomes, so no combination
// of two texts can forge the key of another row.
func OutcomeRowKey(outcomeMatrix OutcomeMatrix, historyIndex int, futureCount int) string {
	var rowKey string = ""
	for futureIndex := 0; futureIndex < futureCount; futureIndex++ {
		if futureIndex > 0 {
			rowKey += "\x00"
		}
		rowKey += outcomeMatrix.OutcomeTexts[historyIndex][futureIndex]
	}
	return rowKey
}

// RequiredBitsCeilingLog2 returns the exact minimum fixed-width bit count
// ceil(log2(classCount)) needed to tell classCount behaviors apart.
func RequiredBitsCeilingLog2(classCount int) int {
	var bitCount int = 0
	for (1 << uint(bitCount)) < classCount {
		bitCount++
	}
	return bitCount
}

// ProjectionCounterexample reports the first witness against one candidate
// state projection, scanning history pairs in order. candidateKeys holds one
// declared candidate state text per history; a witness is a pair of histories
// that the candidate puts in one state, while at least one real future
// observes different outcomes for them. projectionName only labels the report.
func ProjectionCounterexample(outcomeMatrix OutcomeMatrix, projectionName string, candidateKeys []string) (CounterexampleReport, bool, error) {
	if projectionName != ProjectionDiskOnly && projectionName != ProjectionDiskAndEditor {
		return CounterexampleReport{}, false, fmt.Errorf("unknown candidate projection %s", projectionName)
	}
	if len(candidateKeys) != len(outcomeMatrix.HistoryNames) {
		return CounterexampleReport{}, false, fmt.Errorf("%d candidate keys for %d histories", len(candidateKeys), len(outcomeMatrix.HistoryNames))
	}
	var historyCount int = len(outcomeMatrix.HistoryNames)
	for firstHistoryIndex := 0; firstHistoryIndex < historyCount; firstHistoryIndex++ {
		for secondHistoryIndex := firstHistoryIndex + 1; secondHistoryIndex < historyCount; secondHistoryIndex++ {
			if candidateKeys[firstHistoryIndex] != candidateKeys[secondHistoryIndex] {
				continue
			}
			for futureIndex := 0; futureIndex < len(outcomeMatrix.FutureNames); futureIndex++ {
				var firstOutcome string = outcomeMatrix.OutcomeTexts[firstHistoryIndex][futureIndex]
				var secondOutcome string = outcomeMatrix.OutcomeTexts[secondHistoryIndex][futureIndex]
				if firstOutcome != secondOutcome {
					var report CounterexampleReport = CounterexampleReport{
						ProjectionName:     projectionName,
						FirstHistoryIndex:  firstHistoryIndex,
						SecondHistoryIndex: secondHistoryIndex,
						FutureIndex:        futureIndex,
						FirstOutcomeText:   firstOutcome,
						SecondOutcomeText:  secondOutcome,
					}
					return report, true, nil
				}
			}
		}
	}
	return CounterexampleReport{}, false, nil
}

// CounterexampleReport names one explicit witness against a candidate
// projection: two histories with one candidate state and the future that
// separates them.
type CounterexampleReport struct {
	ProjectionName     string
	FirstHistoryIndex  int
	SecondHistoryIndex int
	FutureIndex        int
	FirstOutcomeText   string
	SecondOutcomeText  string
}

// FirstDifferingLine compares two outcome texts and returns the 1-based number
// of the first line that differs, with both lines, or 0 when the texts are
// equal. The comparison is plain text, no patterns.
func FirstDifferingLine(firstText string, secondText string) (int, string, string) {
	var firstLines []string = splitLines(firstText)
	var secondLines []string = splitLines(secondText)
	var lineCount int = len(firstLines)
	if len(secondLines) < lineCount {
		lineCount = len(secondLines)
	}
	for lineIndex := 0; lineIndex < lineCount; lineIndex++ {
		if firstLines[lineIndex] != secondLines[lineIndex] {
			return lineIndex + 1, firstLines[lineIndex], secondLines[lineIndex]
		}
	}
	if len(firstLines) != len(secondLines) {
		return lineCount + 1, "", ""
	}
	return 0, "", ""
}

// splitLines splits one outcome text at its new lines.
func splitLines(text string) []string {
	return strings.Split(text, "\n")
}
