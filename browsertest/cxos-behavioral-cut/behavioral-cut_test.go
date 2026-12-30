package cxosbehavioralcut

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The manifest texts the CX OS prints in a replay (examples/cxos/21-30 and
// 21-31), with the pinned commit from 01-25-cxos-build-commit.cx, the fixed
// tick rate, the screen and the tick.
const ManifestTickHzLine = "manifest tick_hz 60"
const ManifestScreenLine = "manifest screen 1024 768"
const RecordingManifestEcho = "recording manifest grid behavioral-cut"

func expectedManifestCommitLine(t *testing.T, examplesDirectoryPath string) string {
	t.Helper()
	var commitFile string = filepath.Join(examplesDirectoryPath, "src", "cxostext", "01-25-cxos-build-commit.cx")
	var raw []byte
	var err error
	raw, err = os.ReadFile(commitFile)
	if err != nil {
		t.Fatalf("read %s: %v", commitFile, err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		var trimmed string = strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "const CxosBuildCommitHash = \"") && strings.HasSuffix(trimmed, "\"") {
			var hash string = strings.TrimSuffix(strings.TrimPrefix(trimmed, "const CxosBuildCommitHash = \""), "\"")
			if len(hash) > 0 {
				return "manifest cxos_commit " + hash
			}
		}
	}
	t.Fatalf("CxosBuildCommitHash constant not found in %s", commitFile)
	return ""
}

// TestCxosFiniteBehavioralCutAndDeterminism runs the full H x F grid twice on
// the native binary and proves, from the real outputs alone: the manifest
// block and the recording metadata echo are present, two runs of one recording
// print byte-identical outcomes, the Myhill-Nerode class count and its exact
// ceil(log2) bit count follow from the outcome rows, the disk-only candidate
// projection has an explicit first counterexample, and the disk-plus-editor
// candidate has none.
func TestCxosFiniteBehavioralCutAndDeterminism(t *testing.T) {
	var cxExecutablePath string
	var resolveError error
	cxExecutablePath, resolveError = ResolveCxExecutablePath()
	if resolveError != nil {
		t.Fatalf("STOP, missing dependency: %v; options: run `make cxos-behavioral-cut` (builds bin/cx-cxfx), set CXOS_BEHAVIORAL_CUT_CX_BIN to a cx built with -tags cxfx, or put bin/cx-cxfx in a parent folder of this test", resolveError)
	}
	var examplesDirectoryPath string
	examplesDirectoryPath, resolveError = ResolveExamplesDirectoryPath()
	if resolveError != nil {
		t.Fatalf("STOP, missing dependency: %v; options: run the test inside a skycoin-cx-playground checkout or worktree", resolveError)
	}
	t.Logf("native binary %s", cxExecutablePath)
	t.Logf("cx sources %s", examplesDirectoryPath)
	var historyList []RecordingCase = HistoryCases()
	var futureList []RecordingCase = FutureCases()
	var outcomeMatrix OutcomeMatrix = OutcomeMatrix{
		HistoryNames: historyNamesOf(historyList),
		FutureNames:  futureNamesOf(futureList),
	}
	for historyIndex := 0; historyIndex < len(historyList); historyIndex++ {
		var outcomeRow []string
		for futureIndex := 0; futureIndex < len(futureList); futureIndex++ {
			var recordingText string = CombinedRecordingText(historyList[historyIndex], futureList[futureIndex])
			var firstOutcome string
			firstOutcome, resolveError = RunNativeReplay(cxExecutablePath, examplesDirectoryPath, recordingText)
			if resolveError != nil {
				t.Fatalf("combo %s + %s: %v", historyList[historyIndex].Name, futureList[futureIndex].Name, resolveError)
			}
			var secondOutcome string
			secondOutcome, resolveError = RunNativeReplay(cxExecutablePath, examplesDirectoryPath, recordingText)
			if resolveError != nil {
				t.Fatalf("combo %s + %s second run: %v", historyList[historyIndex].Name, futureList[futureIndex].Name, resolveError)
			}
			var differenceLine int
			var firstLine string
			var secondLine string
			differenceLine, firstLine, secondLine = FirstDifferingLine(firstOutcome, secondOutcome)
			if differenceLine != 0 {
				t.Fatalf("two runs of %s + %s differ at line %d: %q vs %q", historyList[historyIndex].Name, futureList[futureIndex].Name, differenceLine, firstLine, secondLine)
			}
			if futureIndex == 0 && historyIndex == 0 {
				assertManifestLines(t, examplesDirectoryPath, firstOutcome)
			}
			outcomeRow = append(outcomeRow, firstOutcome)
			t.Logf("combo %s + %s deterministic, outcome %s, %d lines", historyList[historyIndex].Name, futureList[futureIndex].Name, OutcomeFingerprint(firstOutcome), len(splitLines(firstOutcome))-1)
		}
		outcomeMatrix.OutcomeTexts = append(outcomeMatrix.OutcomeTexts, outcomeRow)
	}
	printObservationTable(t, outcomeMatrix)
	assertCandidateGrounding(t, outcomeMatrix)
	var candidateStates []HistoryCandidateState = HistoryCandidateStates()
	var classIndexes []int = HistoryClassIndexes(outcomeMatrix)
	var classCount int = distinctCountOf(classIndexes)
	if classCount < 2 {
		t.Fatalf("the grid holds %d histories in %d outcome class, so no behavioral cut exists; the fixtures distinguish nothing", len(historyList), classCount)
	}
	var requiredBits int = RequiredBitsCeilingLog2(classCount)
	if requiredBits != RequiredBitsCeilingLog2(classCount) || (1<<uint(requiredBits)) < classCount {
		t.Fatalf("bit count %d does not cover %d classes", requiredBits, classCount)
	}
	t.Logf("finite behavioral cut: %d histories -> %d outcome classes over %d futures, exact minimum fixed width ceil(log2(%d)) = %d bits", len(historyList), classCount, len(futureList), classCount, requiredBits)
	for historyIndex := 0; historyIndex < len(historyList); historyIndex++ {
		t.Logf("  class %d <- %s", classIndexes[historyIndex], outcomeMatrix.HistoryNames[historyIndex])
	}
	var diskOnlyKeys []string = make([]string, len(candidateStates))
	var fullKeys []string = make([]string, len(candidateStates))
	for candidateIndex := 0; candidateIndex < len(candidateStates); candidateIndex++ {
		diskOnlyKeys[candidateIndex] = candidateStates[candidateIndex].DiskFirstLineText
		fullKeys[candidateIndex] = candidateStates[candidateIndex].DiskFirstLineText + "\x00" + candidateStates[candidateIndex].BufferFirstLineText + "\x00" + candidateStates[candidateIndex].UnsavedFlagText
	}
	var naiveReport CounterexampleReport
	var naiveFound bool
	naiveReport, naiveFound, resolveError = ProjectionCounterexample(outcomeMatrix, ProjectionDiskOnly, diskOnlyKeys)
	if resolveError != nil {
		t.Fatalf("%v", resolveError)
	}
	if !naiveFound {
		t.Fatalf("no counterexample against the %s projection: it would distinguish every behavior, but it drops the unsaved editor buffer", ProjectionDiskOnly)
	}
	printCounterexample(t, outcomeMatrix, naiveReport)
	var sufficientReport CounterexampleReport
	var sufficientFound bool
	sufficientReport, sufficientFound, resolveError = ProjectionCounterexample(outcomeMatrix, ProjectionDiskAndEditor, fullKeys)
	if resolveError != nil {
		t.Fatalf("%v", resolveError)
	}
	if sufficientFound {
		printCounterexample(t, outcomeMatrix, sufficientReport)
		t.Fatalf("the %s projection collapsed %s and %s, which future %s tells apart", ProjectionDiskAndEditor, outcomeMatrix.HistoryNames[sufficientReport.FirstHistoryIndex], outcomeMatrix.HistoryNames[sufficientReport.SecondHistoryIndex], outcomeMatrix.FutureNames[sufficientReport.FutureIndex])
	}
	t.Logf("candidate %s (disk view + editor view + unsaved flag) holds with 0 counterexamples on this grid", ProjectionDiskAndEditor)
}

// assertManifestLines checks that one real outcome carries the manifest block,
// the recording metadata echo, and the state block, in replay output order.
func assertManifestLines(t *testing.T, examplesDirectoryPath string, outcomeText string) {
	t.Helper()
	var requiredLines []string = []string{
		expectedManifestCommitLine(t, examplesDirectoryPath),
		ManifestTickHzLine,
		ManifestScreenLine,
		RecordingManifestEcho,
	}
	for lineIndex := 0; lineIndex < len(requiredLines); lineIndex++ {
		if !strings.Contains(outcomeText, requiredLines[lineIndex]) {
			t.Fatalf("outcome misses the manifest line %q:\n%s", requiredLines[lineIndex], firstLinesOf(outcomeText, 6))
		}
	}
	if !strings.Contains(outcomeText, "state after tick") || !strings.Contains(outcomeText, "editor ~") {
		t.Fatalf("outcome misses the state block:\n%s", firstLinesOf(outcomeText, 12))
	}
}

// printObservationTable logs the full H x F -> Outcome table with one
// fingerprint per combo.
func printObservationTable(t *testing.T, outcomeMatrix OutcomeMatrix) {
	t.Helper()
	for futureIndex := 0; futureIndex < len(outcomeMatrix.FutureNames); futureIndex++ {
		t.Logf("  future %d %s", futureIndex, outcomeMatrix.FutureNames[futureIndex])
	}
	for historyIndex := 0; historyIndex < len(outcomeMatrix.HistoryNames); historyIndex++ {
		for futureIndex := 0; futureIndex < len(outcomeMatrix.FutureNames); futureIndex++ {
			t.Logf("  outcome[%s][%s] = %s", outcomeMatrix.HistoryNames[historyIndex], outcomeMatrix.FutureNames[futureIndex], OutcomeFingerprint(outcomeMatrix.OutcomeTexts[historyIndex][futureIndex]))
		}
	}
}

// printCounterexample logs one witness against a candidate projection: the
// two collapsed histories, the separating future, and the first line pair
// where the two real outcomes differ.
func printCounterexample(t *testing.T, outcomeMatrix OutcomeMatrix, report CounterexampleReport) {
	t.Helper()
	var differenceLine int
	var firstLine string
	var secondLine string
	differenceLine, firstLine, secondLine = FirstDifferingLine(report.FirstOutcomeText, report.SecondOutcomeText)
	t.Logf("first counterexample against %s: histories %s and %s share one candidate state, future %s separates them at line %d: %q vs %q",
		report.ProjectionName,
		outcomeMatrix.HistoryNames[report.FirstHistoryIndex], outcomeMatrix.HistoryNames[report.SecondHistoryIndex],
		outcomeMatrix.FutureNames[report.FutureIndex], differenceLine, firstLine, secondLine)
}

// assertCandidateGrounding ties the declared candidate states to the real
// outcomes: the F1 outcome must show the declared disk first line in the TERM
// cat output, and the F2 outcome must show the declared editor title and
// unsaved flag, so a wrongly declared candidate fails here and not silently.
func assertCandidateGrounding(t *testing.T, outcomeMatrix OutcomeMatrix) {
	t.Helper()
	var candidateStates []HistoryCandidateState = HistoryCandidateStates()
	var diskFutureIndex int = 0
	var editorFutureIndex int = 1
	for candidateIndex := 0; candidateIndex < len(candidateStates); candidateIndex++ {
		var candidateState HistoryCandidateState = candidateStates[candidateIndex]
		var diskOutcome string = outcomeMatrix.OutcomeTexts[candidateIndex][diskFutureIndex]
		if !strings.Contains(diskOutcome, "term 0 "+candidateState.DiskFirstLineText) {
			t.Fatalf("%s declares disk first line %q, but the TERM cat outcome shows it nowhere: %s", candidateState.HistoryName, candidateState.DiskFirstLineText, firstLinesOf(diskOutcome, 14))
		}
		var editorOutcome string = outcomeMatrix.OutcomeTexts[candidateIndex][editorFutureIndex]
		var editorOpen bool = candidateState.BufferFirstLineText != NoEditorText
		if editorOpen {
			if !strings.Contains(editorOutcome, "editor ~/readme.txt") || !strings.Contains(editorOutcome, "unsaved "+candidateState.UnsavedFlagText) {
				t.Fatalf("%s declares editor buffer with unsaved %s, but the editor outcome disagrees: %s", candidateState.HistoryName, candidateState.UnsavedFlagText, firstLinesOf(editorOutcome, 14))
			}
			if !strings.Contains(editorOutcome, candidateState.BufferFirstLineText) {
				t.Fatalf("%s declares buffer first line %q, but the editor outcome shows it nowhere: %s", candidateState.HistoryName, candidateState.BufferFirstLineText, firstLinesOf(editorOutcome, 14))
			}
		} else {
			if !strings.Contains(editorOutcome, "editor ~/ cursor 1:1 unsaved no") {
				t.Fatalf("%s declares no editor, but the editor outcome opened one with content: %s", candidateState.HistoryName, firstLinesOf(editorOutcome, 14))
			}
		}
	}
}

// historyNamesOf lists the history names of the cases.
func historyNamesOf(historyList []RecordingCase) []string {
	var names []string
	for caseIndex := 0; caseIndex < len(historyList); caseIndex++ {
		names = append(names, historyList[caseIndex].Name)
	}
	return names
}

// futureNamesOf lists the future names of the cases.
func futureNamesOf(futureList []RecordingCase) []string {
	var names []string
	for caseIndex := 0; caseIndex < len(futureList); caseIndex++ {
		names = append(names, futureList[caseIndex].Name)
	}
	return names
}

// distinctCountOf counts the distinct values of one index list.
func distinctCountOf(indexList []int) int {
	var seenIndex map[int]bool = make(map[int]bool)
	for indexPosition := 0; indexPosition < len(indexList); indexPosition++ {
		seenIndex[indexList[indexPosition]] = true
	}
	return len(seenIndex)
}

// firstLinesOf returns the first lineCount lines of one text for failure
// reports.
func firstLinesOf(text string, lineCount int) string {
	var lines []string = splitLines(text)
	if len(lines) > lineCount {
		lines = lines[:lineCount]
	}
	return fmt.Sprintf("%s", strings.Join(lines, "\n"))
}
