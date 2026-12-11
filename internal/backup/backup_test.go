package backup

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"knightsaver/internal/scan"
)

func TestConcurrentExportsPreserveOriginalAndExistingBackups(t *testing.T) {
	source := filepath.Join(t.TempDir(), "user2.dat")
	data := bytes.Repeat([]byte("save data\x00\xff"), 1000)
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	destination := t.TempDir()
	saves := []*scan.SaveFile{{Name: "user2.dat", Path: source}}
	const count = 8
	results := make(chan *ExportSummary, count)
	var wg sync.WaitGroup
	for range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- ExportBackups(saves, Silksong, destination)
		}()
	}
	wg.Wait()
	close(results)
	seen := make(map[string]bool)
	for result := range results {
		if result.SuccessCount != 1 || result.FailureCount != 0 {
			t.Fatalf("export failed: %+v", result.Results)
		}
		name := result.Results[0].TargetFile
		if seen[name] {
			t.Fatalf("backup overwritten: %s", name)
		}
		seen[name] = true
		copied, err := os.ReadFile(filepath.Join(destination, name))
		if err != nil || !bytes.Equal(copied, data) {
			t.Fatalf("backup content mismatch: %s (%v)", name, err)
		}
	}
	original, err := os.ReadFile(source)
	if err != nil || !bytes.Equal(original, data) {
		t.Fatalf("source changed: %v", err)
	}
}

func TestExportReportsInvalidDestination(t *testing.T) {
	source := filepath.Join(t.TempDir(), "user1.dat")
	if err := os.WriteFile(source, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	// A file cannot be used as a directory; this must fail rather than loop forever.
	result := ExportBackups([]*scan.SaveFile{{Name: "user1.dat", Path: source}}, HollowKnight, source)
	if result.FailureCount != 1 || result.SuccessCount != 0 {
		t.Fatalf("expected destination error: %+v", result)
	}
}
