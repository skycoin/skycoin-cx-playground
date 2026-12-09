package playground

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prashantv/gostub"
)

func TestFunctionalGetExampleFileList(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	// mock
	stubs := gostub.Stub(&exampleNames, []string{"aa", "dd"})
	defer stubs.Reset()
	exampleNameList, _ := json.Marshal(exampleNames)
	{
		handler := http.HandlerFunc(GetExampleFileList)
		handler.ServeHTTP(rr, req)
		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}
		if rr.Body.String() != string(exampleNameList) {
			t.Errorf("handler returned unexpected body: got %v want %v",
				rr.Body.String(), exampleNameList)
		}
	}
}

func TestFunctionalGetExampleFileContent(t *testing.T) {
	mockSuccesBody := `{"examplename": "test.cx"}`
	req, err := http.NewRequest("POST", "/", strings.NewReader(mockSuccesBody))
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	mockSuccesRespone := `package main; import "sys/string";

	func main() {
			string.PrintLine("Hello, world example1!");
	`
	stubs := gostub.Stub(&getExampleFileContent, func(name string) (string, error) {
		return mockSuccesRespone, nil
	})
	defer stubs.Reset()
	handler := http.HandlerFunc(GetExampleFileContent)
	handler.ServeHTTP(rr, req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
	if rr.Body.String() != string(mockSuccesRespone) {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), mockSuccesRespone)
	}

}

func TestIntegrationRunProgram(t *testing.T) {
	mockSuccesRequest := `package main; import "sys/string";

	func main() {
		string.PrintLine("Hello, World!");
	}
	`
	mockSuccesResponse := "Hello, World!"
	data, _ := json.Marshal(&SourceCode{
		Code: mockSuccesRequest,
	})
	req, err := http.NewRequest("POST", "/",
		bytes.NewBuffer(data))
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(RunProgram)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
	if !strings.HasPrefix(rr.Body.String(), mockSuccesResponse+"\n") {
		t.Errorf("handler returned wrong Body: got:%v want:%v",
			rr.Body.String(),
			mockSuccesResponse)
	}
}

// TestMain serves the child process that RunProgram starts, which is this
// test binary run with ChildEvalArg.
func TestMain(m *testing.M) {
	if code, ok := RunChild(os.Args); ok {
		os.Exit(code)
	}
	os.Exit(m.Run())
}
