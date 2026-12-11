package backup

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"knightsaver/internal/scan"
)

type GameType int

const (
	HollowKnight GameType = iota
	Silksong
)

type ExportResult struct {
	SourceFile string
	TargetFile string
	Success    bool
	Error      string
}

type ExportSummary struct {
	Results      []ExportResult
	TotalFiles   int
	SuccessCount int
	FailureCount int
	DestFolder   string
}

func ExportBackups(saves []*scan.SaveFile, gameType GameType, destFolder string) *ExportSummary {
	summary := &ExportSummary{
		Results:    make([]ExportResult, 0),
		TotalFiles: len(saves),
		DestFolder: destFolder,
	}

	today := time.Now().Format("20060102")
	var prefix string

	switch gameType {
	case HollowKnight:
		prefix = "hk"
	case Silksong:
		prefix = "ss"
	}

	for _, save := range saves {
		result := ExportResult{
			SourceFile: save.Name,
		}

		// Extract user number from filename (e.g., "user1.dat" -> "1")
		userNum := strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(save.Name), "user"), ".dat")

		// Reserve the destination exclusively, including when exports run concurrently.
		var targetPath string
		var err error
		for {
			var targetName string
			targetName, err = generateBackupFilename(prefix, userNum, today, destFolder)
			if err != nil {
				break
			}
			result.TargetFile = targetName
			targetPath = filepath.Join(destFolder, targetName)
			err = copyFile(save.Path, targetPath)
			if !errors.Is(err, os.ErrExist) {
				break
			}
		}
		if err != nil {
			result.Success = false
			result.Error = err.Error()
			summary.FailureCount++
		} else {
			result.Success = true
			summary.SuccessCount++

			// Try to preserve modification time
			if stat, err := os.Stat(save.Path); err == nil {
				os.Chtimes(targetPath, stat.ModTime(), stat.ModTime())
			}
		}

		summary.Results = append(summary.Results, result)
	}

	return summary
}

func generateBackupFilename(prefix, userNum, date, destFolder string) (string, error) {
	baseFilename := fmt.Sprintf("%s-user%s-%s.dat", prefix, userNum, date)
	targetPath := filepath.Join(destFolder, baseFilename)

	// Check if file already exists
	if _, err := os.Lstat(targetPath); os.IsNotExist(err) {
		return baseFilename, nil
	} else if err != nil {
		return "", err
	}

	// File exists, generate suffix
	suffix := 2
	for {
		filename := fmt.Sprintf("%s-user%s-%s-%d.dat", prefix, userNum, date, suffix)
		targetPath = filepath.Join(destFolder, filename)
		if _, err := os.Lstat(targetPath); os.IsNotExist(err) {
			return filename, nil
		} else if err != nil {
			return "", err
		}
		suffix++
	}
}

func copyFile(src, dest string) (err error) {
	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()
	before, err := srcFile.Stat()
	if err != nil {
		return err
	}
	if !before.Mode().IsRegular() {
		return fmt.Errorf("source is not a regular file: %s", src)
	}

	// Create destination file
	destFile, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer func() {
		destFile.Close()
		if err != nil {
			os.Remove(dest)
		}
	}()

	// Copy the file contents
	sourceHash := sha256.New()
	_, err = io.Copy(io.MultiWriter(destFile, sourceHash), srcFile)
	if err != nil {
		return fmt.Errorf("failed to copy file contents: %w", err)
	}
	if err = destFile.Sync(); err != nil {
		return err
	}
	if _, err = destFile.Seek(0, io.SeekStart); err != nil {
		return err
	}
	destHash := sha256.New()
	if _, err = io.Copy(destHash, destFile); err != nil {
		return err
	}
	if !bytes.Equal(sourceHash.Sum(nil), destHash.Sum(nil)) {
		return fmt.Errorf("SHA-256 verification failed: %s", dest)
	}
	// Re-read the source to detect changes while copying (e.g. an active game).
	if _, err = srcFile.Seek(0, io.SeekStart); err != nil {
		return err
	}
	currentHash := sha256.New()
	if _, err = io.Copy(currentHash, srcFile); err != nil {
		return err
	}
	after, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) || !bytes.Equal(sourceHash.Sum(nil), currentHash.Sum(nil)) {
		return fmt.Errorf("save changed during backup: %s; close the game and retry", src)
	}
	return destFile.Close()
}

func (gt GameType) String() string {
	switch gt {
	case HollowKnight:
		return "Hollow Knight"
	case Silksong:
		return "Silksong"
	default:
		return "Unknown"
	}
}
