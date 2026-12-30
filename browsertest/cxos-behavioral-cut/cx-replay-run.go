// Package cxosbehavioralcut runs native cx replays of the CX OS examples and
// computes the Finite Behavioral Cut of a History x Future recording grid.
// The CX OS sources import sys/gl and sys/glfw, so the replays need the cx
// built with the cxfx tag, bin/cx-cxfx. It uses only the Go standard library.
package cxosbehavioralcut

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ReplayRunSeconds bounds one native replay process.
const ReplayRunSeconds = 120

// RecordingFileName is the file name inside every run folder. One fixed name
// keeps the term folder listing identical across runs.
const RecordingFileName = "case.rec"

// GuiCxExecutableFileName names the native cx built with the cxfx tag, which
// holds the sys/gl and sys/glfw opcodes the CX OS sources import.
const GuiCxExecutableFileName = "cx-cxfx"

// PlainCxExecutableFileName names the native cx built without the cxfx tag,
// which browser-test leaves in bin/cx and which lacks those opcodes.
const PlainCxExecutableFileName = "cx"

// GuiBuildMissingText is the text of the compile error cx prints when a
// program imports sys/gl or sys/glfw and cx was built without the cxfx tag.
const GuiBuildMissingText = "needs a GUI build of cx"

// CxExecutableCandidateListFor lists bin/<executableFileName> in every folder
// from workingDirectory up to the filesystem root, nearest first, then the
// same file in the fallback checkout at $HOME/repo/skycoin-cx-playground/bin.
// An empty workingDirectory skips the walk-up.
func CxExecutableCandidateListFor(executableFileName string, workingDirectory string) []string {
	var candidateList []string
	if workingDirectory != "" {
		var folder string = workingDirectory
		for walkStep := 0; walkStep < 8; walkStep++ {
			candidateList = append(candidateList, filepath.Join(folder, "bin", executableFileName))
			var parentFolder string = filepath.Dir(folder)
			if parentFolder == folder {
				break
			}
			folder = parentFolder
		}
	}
	var homeDirectory string
	var homeError error
	homeDirectory, homeError = os.UserHomeDir()
	if homeError == nil {
		candidateList = append(candidateList, filepath.Join(homeDirectory, "repo", "skycoin-cx-playground", "bin", executableFileName))
	}
	return candidateList
}

// ResolveCxExecutablePath finds the native cx binary. Order: the
// CXOS_BEHAVIORAL_CUT_CX_BIN environment variable (a relative path resolves
// from the working directory of the test binary, which is the package
// folder), bin/cx-cxfx found by
// walking up from the working directory and then in
// $HOME/repo/skycoin-cx-playground/bin, the cx on PATH, then bin/cx in the
// same two places. The cxfx build comes before every plain cx because the
// replays import sys/gl and sys/glfw.
func ResolveCxExecutablePath() (string, error) {
	var workingDirectory string
	var workingDirectoryError error
	workingDirectory, workingDirectoryError = os.Getwd()
	if workingDirectoryError != nil {
		workingDirectory = ""
	}
	var candidateList []string
	var envPath string = os.Getenv("CXOS_BEHAVIORAL_CUT_CX_BIN")
	if envPath != "" {
		candidateList = append(candidateList, envPath)
	}
	candidateList = append(candidateList, CxExecutableCandidateListFor(GuiCxExecutableFileName, workingDirectory)...)
	var pathPath string
	var lookError error
	pathPath, lookError = exec.LookPath("cx")
	if lookError == nil {
		candidateList = append(candidateList, pathPath)
	}
	candidateList = append(candidateList, CxExecutableCandidateListFor(PlainCxExecutableFileName, workingDirectory)...)
	for candidateIndex := 0; candidateIndex < len(candidateList); candidateIndex++ {
		var candidatePath string = candidateList[candidateIndex]
		var statResult os.FileInfo
		var statError error
		statResult, statError = os.Stat(candidatePath)
		if statError == nil && !statResult.IsDir() && statResult.Mode()&0111 != 0 {
			return candidatePath, nil
		}
	}
	return "", fmt.Errorf("native cx binary not found: looked at CXOS_BEHAVIORAL_CUT_CX_BIN, bin/cx-cxfx and bin/cx walking up from %s and in ~/repo/skycoin-cx-playground/bin, and cx on PATH; `make cxos-behavioral-cut` builds bin/cx-cxfx; last look error: %w", workingDirectory, lookError)
}

// ResolveExamplesDirectoryPath walks up from the working directory until a
// folder holds examples/cxos/21-32-cxos-main.cx, and returns that examples/cxos
// path. It returns an error when no parent folder holds the CX OS sources.
func ResolveExamplesDirectoryPath() (string, error) {
	var workingDirectory string
	var workingDirectoryError error
	workingDirectory, workingDirectoryError = os.Getwd()
	if workingDirectoryError != nil {
		return "", workingDirectoryError
	}
	var folder string = workingDirectory
	for walkStep := 0; walkStep < 8; walkStep++ {
		var candidatePath string = filepath.Join(folder, "examples", "cxos")
		var mainPath string = filepath.Join(candidatePath, "21-32-cxos-main.cx")
		if _, statError := os.Stat(mainPath); statError == nil {
			return candidatePath, nil
		}
		var parentFolder string = filepath.Dir(folder)
		if parentFolder == folder {
			break
		}
		folder = parentFolder
	}
	return "", fmt.Errorf("examples/cxos with 21-32-cxos-main.cx not found above %s", workingDirectory)
}

// RunNativeReplay writes one recording and the untouched readme.txt into a
// fresh empty folder and runs the native binary on examples/cxos in replay
// mode there. It returns the stdout text, which carries the manifest block and
// the state block of examples/cxos/21-30. A cx built without the cxfx tag
// returns GuiBuildMissingError.
func RunNativeReplay(cxExecutablePath string, examplesDirectoryPath string, recordingText string) (string, error) {
	var runFolderPath string
	var mkdirError error
	runFolderPath, mkdirError = os.MkdirTemp("", "cxos-behavioral-cut-run-")
	if mkdirError != nil {
		return "", mkdirError
	}
	defer os.RemoveAll(runFolderPath)
	var recordingPath string = filepath.Join(runFolderPath, RecordingFileName)
	var writeError error = os.WriteFile(recordingPath, []byte(recordingText), 0644)
	if writeError != nil {
		return "", writeError
	}
	var readmePath string = filepath.Join(runFolderPath, "readme.txt")
	writeError = os.WriteFile(readmePath, []byte(ReadmeBaselineText), 0644)
	if writeError != nil {
		return "", writeError
	}
	var runContext context.Context
	var cancelRun context.CancelFunc
	runContext, cancelRun = context.WithTimeout(context.Background(), ReplayRunSeconds*time.Second)
	defer cancelRun()
	var command *exec.Cmd = exec.CommandContext(runContext, cxExecutablePath, "--enable=file,clock,graphics,net", examplesDirectoryPath, "++1024", "++768", "++replay", "++"+RecordingFileName)
	command.Dir = runFolderPath
	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	command.Stdout = &stdoutBuffer
	command.Stderr = &stderrBuffer
	var runError error = command.Run()
	var stderrText string = stderrBuffer.String()
	var stdoutText string = stdoutBuffer.String()
	if strings.Contains(stderrText, GuiBuildMissingText) || strings.Contains(stdoutText, GuiBuildMissingText) {
		return stdoutText, GuiBuildMissingError(cxExecutablePath, stderrText, stdoutText)
	}
	if runError != nil {
		return stdoutText, fmt.Errorf("native replay failed: %w\ncommand: %s\nstderr: %s\nstdout: %s", runError, command.String(), strings.TrimSpace(stderrText), strings.TrimSpace(stdoutText))
	}
	if strings.Contains(stdoutText, "replay error") {
		return stdoutText, fmt.Errorf("native replay reported a replay error\nstdout: %s", strings.TrimSpace(stdoutText))
	}
	return stdoutText, nil
}

// GuiBuildMissingError returns the error for a native cx built without the
// cxfx tag. That cx stops at the first import of sys/gl or sys/glfw with the
// compile error GuiBuildMissingText. The error quotes the first line of the
// cx output that holds that text, and names the two ways to get a cx that
// runs the replays.
func GuiBuildMissingError(cxExecutablePath string, stderrText string, stdoutText string) error {
	var outputLineList []string = strings.Split(stderrText+"\n"+stdoutText, "\n")
	var evidenceLine string = ""
	for lineIndex := 0; lineIndex < len(outputLineList); lineIndex++ {
		if strings.Contains(outputLineList[lineIndex], GuiBuildMissingText) {
			evidenceLine = strings.TrimSpace(outputLineList[lineIndex])
			break
		}
	}
	return fmt.Errorf("native cx %s was built without -tags cxfx, so it cannot compile the CX OS replays, which import sys/gl and sys/glfw\ncx said: %s\nfix: build a GUI cx with `cd web && go build -tags cxfx -o ../bin/cx-cxfx github.com/skycoin/skycoin-cx`, or run `make cxos-behavioral-cut` in the skycoin-cx-playground checkout", cxExecutablePath, evidenceLine)
}
