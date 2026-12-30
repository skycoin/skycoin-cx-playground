package cxosbehavioralcut

import "fmt"

// RecordingCase is one part of a recording: a named list of lines in the
// TICK EVENT ARG1 ARG2 syntax that examples/cxos/21-08 reads.
type RecordingCase struct {
	Name  string
	Lines []string
}

// FinalTickNumber is the end pad of every combined recording. The pad makes
// every combo print the same final tick, so outcome differences come from
// behavior and never from a tick count.
const FinalTickNumber = 220

// ReadmeBaselineText is the untouched content of readme.txt in the working
// folder of every run. The histories edit it only through the editor.
const ReadmeBaselineText = "hello from readme\nsecond line\n"

// RecordingManifestLine is the # manifest metadata line that every generated
// recording carries, so a run also exercises the metadata support of
// examples/cxos/21-31.
const RecordingManifestLine = "# manifest grid behavioral-cut"

// The GLFW key codes and modifier bits of the fixtures, as
// examples/cxos/src/cxostext/01-01-key-codes.cx defines them.
const (
	keyPeriod       = 46
	keySpace        = 32
	keyLetterA      = 65
	keyLetterC      = 67
	keyLetterD      = 68
	keyLetterE      = 69
	keyLetterL      = 76
	keyLetterM      = 77
	keyLetterO      = 79
	keyLetterR      = 82
	keyLetterS      = 83
	keyLetterT      = 84
	keyLetterX      = 88
	keyEnter        = 257
	keyBackspace    = 259
	modifierShift   = 1
	modifierControl = 2
)

// typedReadmeTxtKeys types readme.txt one character at a time, as {key, modifier}.
var typedReadmeTxtKeys [][2]int = [][2]int{
	{keyLetterR, 0}, {keyLetterE, 0}, {keyLetterA, 0}, {keyLetterD, 0}, {keyLetterM, 0}, {keyLetterE, 0},
	{keyPeriod, 0}, {keyLetterT, 0}, {keyLetterX, 0}, {keyLetterT, 0},
}

// typedCatKeys types cat followed by one space, as {key, modifier}.
var typedCatKeys [][2]int = [][2]int{
	{keyLetterC, 0}, {keyLetterA, 0}, {keyLetterT, 0}, {keySpace, 0},
}

// keyLines turns a tick and {key, modifier} pairs into key event lines, two
// ticks apart.
func keyLines(firstTickNumber int, keyPairs [][2]int) []string {
	var lines []string
	var tickNumber int = firstTickNumber
	for pairIndex := 0; pairIndex < len(keyPairs); pairIndex++ {
		lines = append(lines, fmt.Sprintf("%d key %d %d", tickNumber, keyPairs[pairIndex][0], keyPairs[pairIndex][1]))
		tickNumber += 2
	}
	return lines
}

// openReadmeInEditorLines ends the boot screen, opens EDITOR, and loads
// ~/readme.txt through the ctrl+O path row. The cursor sits at line 1 column 0
// of the clean file, and the editor never held an unsaved change.
func openReadmeInEditorLines() []string {
	var lines []string = []string{
		"10 key 65 0",       // a key ends the boot screen
		"20 windowopen 8 1", // EDITOR opens with an empty buffer
		"30 key 79 2",       // ctrl+O asks for a path
	}
	lines = append(lines, keyLines(32, typedReadmeTxtKeys)...)
	lines = append(lines, fmt.Sprintf("52 key %d 0", keyEnter)) // enter loads ~/readme.txt
	return lines
}

// HistoryCases returns the five concrete histories of the spec. H1..H4 load
// readme.txt into EDITOR; H0 never opens it. Every history ends by tick 70.
func HistoryCases() []RecordingCase {
	var historyList []RecordingCase
	// H0: untouched readme.txt on disk, no editor window.
	historyList = append(historyList, RecordingCase{Name: "h0-untouched", Lines: []string{
		"10 key 65 0",
	}})
	// H1: readme.txt in EDITOR, X inserted at line 1 column 0, unsaved.
	var h1Lines []string = openReadmeInEditorLines()
	h1Lines = append(h1Lines, keyLines(60, [][2]int{{keyLetterX, modifierShift}})...)
	historyList = append(historyList, RecordingCase{Name: "h1-insert-unsaved", Lines: h1Lines})
	// H2: H1 plus ctrl+S, so the disk holds the X.
	var h2Lines []string = append(append([]string{}, h1Lines...), fmt.Sprintf("70 key %d %d", keyLetterS, modifierControl))
	historyList = append(historyList, RecordingCase{Name: "h2-insert-saved", Lines: h2Lines})
	// H3: H1 plus backspace. The text is back to the disk text, the buffer
	// counts as unsaved.
	var h3Lines []string = append(append([]string{}, h1Lines...), fmt.Sprintf("70 key %d 0", keyBackspace))
	historyList = append(historyList, RecordingCase{Name: "h3-insert-backspaced", Lines: h3Lines})
	// H4: readme.txt in EDITOR, then TERM runs ls.
	var h4Lines []string = openReadmeInEditorLines()
	h4Lines = append(h4Lines, "60 windowopen 0 1")
	h4Lines = append(h4Lines, keyLines(62, [][2]int{{keyLetterL, 0}, {keyLetterS, 0}})...)
	h4Lines = append(h4Lines, fmt.Sprintf("66 key %d 0", keyEnter))
	historyList = append(historyList, RecordingCase{Name: "h4-open-and-ls", Lines: h4Lines})
	return historyList
}

// FutureCases returns the three observation probes of the spec. Each future
// starts at tick 100, after every history, and ends by tick 132.
func FutureCases() []RecordingCase {
	var futureList []RecordingCase
	// F1: TERM cats readme.txt, so the outcome shows the disk content.
	var f1Lines []string = []string{"100 windowopen 0 1"}
	f1Lines = append(f1Lines, keyLines(102, typedCatKeys)...)
	f1Lines = append(f1Lines, keyLines(110, typedReadmeTxtKeys)...)
	f1Lines = append(f1Lines, fmt.Sprintf("130 key %d 0", keyEnter))
	futureList = append(futureList, RecordingCase{Name: "f1-term-cat-disk", Lines: f1Lines})
	// F2: EDITOR is raised, so the outcome shows the buffer and the * title.
	futureList = append(futureList, RecordingCase{Name: "f2-editor-observe", Lines: []string{
		"100 windowopen 8 1",
	}})
	// F3: EDITOR saves with ctrl+S, then TERM cats readme.txt.
	var f3Lines []string = []string{
		"100 windowopen 8 1",
		fmt.Sprintf("102 key %d %d", keyLetterS, modifierControl),
		"104 windowopen 0 1",
	}
	f3Lines = append(f3Lines, keyLines(106, typedCatKeys)...)
	f3Lines = append(f3Lines, keyLines(114, typedReadmeTxtKeys)...)
	f3Lines = append(f3Lines, fmt.Sprintf("132 key %d 0", keyEnter))
	futureList = append(futureList, RecordingCase{Name: "f3-save-then-cat", Lines: f3Lines})
	return futureList
}

// CombinedRecordingText joins one history and one future into the text of one
// recording, with a comment header, the shared manifest metadata line, and the
// shared end pad.
func CombinedRecordingText(historyCase RecordingCase, futureCase RecordingCase) string {
	var combinedText string = fmt.Sprintf("# history %s + future %s\n", historyCase.Name, futureCase.Name)
	combinedText += RecordingManifestLine + "\n"
	for lineIndex := 0; lineIndex < len(historyCase.Lines); lineIndex++ {
		combinedText += historyCase.Lines[lineIndex] + "\n"
	}
	for lineIndex := 0; lineIndex < len(futureCase.Lines); lineIndex++ {
		combinedText += futureCase.Lines[lineIndex] + "\n"
	}
	combinedText += fmt.Sprintf("%d end\n", FinalTickNumber)
	return combinedText
}

// HistoryCandidateState is the declared candidate state of one history: what
// the disk holds, what buffer the editor holds, and whether that buffer counts
// as unsaved. The disk-content-only candidate keeps DiskFirstLineText and
// drops the editor fields; the full candidate keeps all three. The verifier
// tests both candidates against the real outcomes, it never trusts them.
type HistoryCandidateState struct {
	HistoryName         string
	DiskFirstLineText   string
	BufferFirstLineText string
	UnsavedFlagText     string
}

// ReadmeFirstLineText is the first line of the untouched readme.txt.
const ReadmeFirstLineText = "hello from readme"

// ReadmeFirstLineWithXText is the first line after the X of H1 landed on disk.
const ReadmeFirstLineWithXText = "Xhello from readme"

// NoEditorText marks that a history opened no editor, so it holds no buffer.
const NoEditorText = "no editor"

// HistoryCandidateStates declares the candidate state of each history, in the
// order of HistoryCases.
func HistoryCandidateStates() []HistoryCandidateState {
	var candidateList []HistoryCandidateState
	candidateList = append(candidateList, HistoryCandidateState{
		HistoryName:         "h0-untouched",
		DiskFirstLineText:   ReadmeFirstLineText,
		BufferFirstLineText: NoEditorText,
		UnsavedFlagText:     NoEditorText,
	})
	candidateList = append(candidateList, HistoryCandidateState{
		HistoryName:         "h1-insert-unsaved",
		DiskFirstLineText:   ReadmeFirstLineText,
		BufferFirstLineText: ReadmeFirstLineWithXText,
		UnsavedFlagText:     "yes",
	})
	candidateList = append(candidateList, HistoryCandidateState{
		HistoryName:         "h2-insert-saved",
		DiskFirstLineText:   ReadmeFirstLineWithXText,
		BufferFirstLineText: ReadmeFirstLineWithXText,
		UnsavedFlagText:     "no",
	})
	candidateList = append(candidateList, HistoryCandidateState{
		HistoryName:         "h3-insert-backspaced",
		DiskFirstLineText:   ReadmeFirstLineText,
		BufferFirstLineText: ReadmeFirstLineText,
		UnsavedFlagText:     "yes",
	})
	candidateList = append(candidateList, HistoryCandidateState{
		HistoryName:         "h4-open-and-ls",
		DiskFirstLineText:   ReadmeFirstLineText,
		BufferFirstLineText: ReadmeFirstLineText,
		UnsavedFlagText:     "no",
	})
	return candidateList
}
