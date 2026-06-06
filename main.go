package main

import (
	"flag"
	"fmt"
	"os"
)

func printHelp() {
	helpText := `tracksync - Synchronize Rekordbox playlists to Apple Music

Usage:
  tracksync <command> [flags]

Commands:
  init        Initialize a default tracksync.json configuration file in the current directory
  rb2music    Synchronize Rekordbox XML playlists to the Apple Music app

Flags:
  -config     Path to the configuration file (default: ./tracksync.json)
  -dry-run    Preview changes without applying them
  -clean      Delete ALL existing playlists in Apple Music before syncing (requires [y/N] confirmation)

Examples:
  tracksync init
  tracksync -config ~/my-tracksync.json rb2music
  tracksync rb2music -dry-run
  tracksync rb2music -clean
`
	fmt.Print(helpText)
}

func main() {
	configPath := flag.String("config", "tracksync.json", "path to tracksync.json configuration file")
	dryRun := flag.Bool("dry-run", false, "preview changes without applying them")
	flag.Usage = printHelp
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		printHelp()
		os.Exit(1)
	}

	command := args[0]

	switch command {
	case "init":
		runInit(*configPath)
	case "rb2music":
		// flag.Parse() stops at the first non-flag arg, so flags after
		// the command name need manual handling.
		dryRun := *dryRun
		clean := false
		for _, a := range args[1:] {
			switch a {
			case "-dry-run":
				dryRun = true
			case "-clean":
				clean = true
			}
		}
		runRbToMusic(*configPath, dryRun, clean)
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printHelp()
		os.Exit(1)
	}
}

func runInit(configPath string) {
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("Error: Configuration file already exists at %s\n", configPath)
		os.Exit(1)
	}

	cfg := DefaultConfig()
	if err := SaveConfig(configPath, cfg); err != nil {
		fmt.Printf("Error: Failed to save config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully initialized default configuration file at %s\n", configPath)
	fmt.Println("Please verify and update the paths as needed before running sync commands.")
}

func runRbToMusic(configPath string, dryRun bool, clean bool) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		fmt.Printf("Error: Failed to load config from %s: %v\n", configPath, err)
		fmt.Println("Run 'tracksync init' to create a default configuration file.")
		os.Exit(1)
	}

	inputPath := cfg.RekordboxToMusic.InputXMLPath

	// Validate input file exists
	if _, err := os.Stat(inputPath); err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: Rekordbox XML file not found at %s\n", inputPath)
			fmt.Println("Export your collection from Rekordbox (File > Export Collection in XML format) and update rekordbox_to_music.input_xml_path in your config if needed.")
		} else {
			fmt.Printf("Error: Cannot access %s: %v\n", inputPath, err)
		}
		os.Exit(1)
	}

	fmt.Printf("Parsing Rekordbox XML from %s...\n", inputPath)
	rx, err := ReadRekordboxXML(inputPath)
	if err != nil {
		fmt.Printf("Error: Failed to read Rekordbox XML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d tracks in Rekordbox collection.\n", len(rx.Collection.Tracks))

	trackMap := make(map[int]string)
	for _, track := range rx.Collection.Tracks {
		trackMap[track.TrackID] = track.Location
	}

	whitelist := make(map[string]bool)
	for _, name := range cfg.RekordboxToMusic.PlaylistWhitelist {
		whitelist[name] = true
	}

	flatPlaylists := FlattenPlaylists(rx.Playlists.Nodes, trackMap, whitelist)

	// Clean mode: nuke existing playlists before syncing
	if clean {
		if dryRun {
			fmt.Println("\n[CLEAN] Would delete ALL existing playlists in Apple Music before syncing.")
		} else {
			fmt.Println()
			if ConfirmNuke() {
				if err := NukePlaylists(); err != nil {
					fmt.Printf("Error: Failed to clean playlists: %v\n", err)
					os.Exit(1)
				}
			} else {
				fmt.Println("[CLEAN] Aborted. No playlists were deleted.")
			}
		}
	}

	if dryRun {
		fmt.Println("\n[DRY-RUN] Would create/update the following playlists in Apple Music:")
		for _, pl := range flatPlaylists {
			fmt.Printf("  • %s (%d tracks)\n", pl.Name, len(pl.Paths))
			for i, p := range pl.Paths {
				if i >= 5 {
					fmt.Printf("      ... and %d more\n", len(pl.Paths)-5)
					break
				}
				fmt.Printf("      - %s\n", p)
			}
		}
		fmt.Printf("\n[DRY-RUN] %d playlist(s) would be synced. No changes were made.\n", len(flatPlaylists))
		return
	}

	fmt.Printf("Syncing %d playlists to Apple Music app...\n", len(flatPlaylists))
	if err := SyncToMusicApp(flatPlaylists); err != nil {
		fmt.Printf("Error: Failed to sync to Apple Music app: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Sync completed. Playlists successfully updated in Apple Music.")
}
