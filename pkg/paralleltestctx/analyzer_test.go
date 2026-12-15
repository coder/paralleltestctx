package paralleltestctx

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// The packages share one call so that they are analyzed concurrently, as a
// real driver does, and `go test -race` sees unsynchronized analyzer state.
func TestDefault(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, Analyzer(), "basic", "outervars", "closures")
}

func TestCustomNoReceiver(t *testing.T) {
	testdata := analysistest.TestData()

	// Test with additional custom timeout functions (standard ones are always included)
	analyzer := Analyzer()
	if err := analyzer.Flags.Set("custom-funcs", "Context,TestutilWithTimeout,factory.CreateContext"); err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, testdata, analyzer, "custom")
}

func TestCustomWithReceiver(t *testing.T) {
	testdata := analysistest.TestData()

	analyzer := Analyzer()
	if err := analyzer.Flags.Set("custom-funcs", "testutil.Context,foo.Context,factory.CreateContext,TestutilWithTimeout"); err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, testdata, analyzer, "custom")
}
