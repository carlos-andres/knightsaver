// knightsaver-backup exports primary save files without launching the GUI.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"knightsaver/internal/backup"
	"knightsaver/internal/paths"
	"knightsaver/internal/scan"
)

func main() {
	game := flag.String("game", "silksong", "game to back up: silksong or hollow-knight")
	source := flag.String("source", "", "override the detected save directory")
	dest := flag.String("dest", "backups", "destination directory (outside the save directory)")
	flag.Parse()
	log.SetFlags(0)
	gamePaths, err := paths.GetGamePaths()
	if err != nil {
		log.Fatal(err)
	}
	var detected string
	var gameType backup.GameType
	switch *game {
	case "silksong":
		detected = gamePaths.Silksong
		gameType = backup.Silksong
	case "hollow-knight":
		detected = gamePaths.HollowKnight
	default:
		fmt.Fprintln(os.Stderr, "unknown game:", *game)
		os.Exit(2)
	}
	if *source == "" {
		*source = detected
	}
	saves, err := scan.ScanDirectory(*source)
	if err != nil {
		log.Fatal(err)
	}
	if len(saves) == 0 {
		log.Fatal("no primary saves (userN.dat) found in ", *source)
	}
	destination := filepath.Join(*dest, *game)
	if err := os.MkdirAll(destination, 0700); err != nil {
		log.Fatal(err)
	}
	summary := backup.ExportBackups(saves, gameType, destination)
	for _, result := range summary.Results {
		if result.Success {
			fmt.Println("Created and SHA-256 verified:", filepath.Join(destination, result.TargetFile))
		} else {
			fmt.Fprintf(os.Stderr, "%s: %s\n", result.SourceFile, result.Error)
		}
	}
	if summary.FailureCount > 0 {
		os.Exit(1)
	}
}
