package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type SyncPlaylistInput struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
}

// runJXAScript pipes a JavaScript JXA string to `osascript -l JavaScript` and returns stdout.
func runJXAScript(script string) ([]byte, error) {
	cmd := exec.Command("osascript", "-l", "JavaScript")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to open stdin pipe: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start osascript: %v", err)
	}

	_, err = io.WriteString(stdin, script)
	if err != nil {
		return nil, fmt.Errorf("failed to write script: %v", err)
	}
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("osascript error: %v, stderr: %s", err, stderr.String())
	}

	return stdout.Bytes(), nil
}

// SyncResult holds per-playlist results from a sync operation.
type SyncResult struct {
	TotalFailures int `json:"total_failures"`
}

// SyncToMusicApp creates playlists and adds track files to Apple Music.
func SyncToMusicApp(playlists []SyncPlaylistInput) error {
	playlistJson, err := json.Marshal(playlists)
	if err != nil {
		return fmt.Errorf("failed to marshal playlists to JSON: %v", err)
	}

	jxaScript := fmt.Sprintf(`
(function() {
  var Music = Application('Music');
  Music.activate();
  delay(1);
  
  var playlistsToSync = %s;
  var totalFailures = 0;
  
  for (var i = 0; i < playlistsToSync.length; i++) {
      var plInfo = playlistsToSync[i];
      var plName = plInfo.name;
      var plFailures = 0;
      
      // Delete existing playlist to ensure clean sync without duplicates
      try {
          var existing = Music.userPlaylists.byName(plName);
          existing.delete();
      } catch(e) {}
      
      var playlist = Music.UserPlaylist({ name: plName }).make();
      
      for (var j = 0; j < plInfo.paths.length; j++) {
          var p = plInfo.paths[j];
          try {
              var pathStr = p;
              if (pathStr.indexOf("file://localhost") === 0) {
                  pathStr = decodeURIComponent(pathStr.substring(16));
              } else if (pathStr.indexOf("file://") === 0) {
                  pathStr = decodeURIComponent(pathStr.substring(7));
              }
              
              var trackPath = Path(pathStr);
              Music.add(trackPath, { to: playlist });
          } catch(e) {
              plFailures++;
          }
      }
      
      if (plFailures > 0) {
          console.log("WARNING: " + plFailures + " track(s) failed to import in playlist '" + plName + "'");
      }
      totalFailures += plFailures;
  }
  return JSON.stringify({total_failures: totalFailures});
})()
`, string(playlistJson))

	output, err := runJXAScript(jxaScript)
	if err != nil {
		return err
	}

	var result SyncResult
	if err := json.Unmarshal(output, &result); err != nil {
		return fmt.Errorf("failed to decode JXA sync response: %v, raw output: %s", err, string(output))
	}

	if result.TotalFailures > 0 {
		fmt.Printf("\nWarning: %d track(s) failed to import across all playlists.\n", result.TotalFailures)
		fmt.Println("This usually means the file is no longer at the expected path on disk.")
	}

	return nil
}

type nukeResponse struct {
	Deleted int    `json:"deleted"`
	Error   string `json:"error"`
}

// NukePlaylists deletes all user playlists in Apple Music.
func NukePlaylists() error {
	jxaScript := `
(function() {
  var Music = Application('Music');
  Music.activate();
  delay(1);
  var playlists = Music.userPlaylists();
  var deleted = 0;
  for (var i = 0; i < playlists.length; i++) {
    try {
      playlists[i].delete();
      deleted++;
    } catch(e) {}
  }
  return JSON.stringify({deleted: deleted, error: ""});
})()
`
	output, err := runJXAScript(jxaScript)
	if err != nil {
		return err
	}

	var resp nukeResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return fmt.Errorf("failed to decode nuke response: %v, raw output: %s", err, string(output))
	}

	if resp.Error != "" {
		return fmt.Errorf("JXA nuke reported error: %s", resp.Error)
	}

	fmt.Printf("[CLEAN] Deleted %d playlist(s).\n", resp.Deleted)
	return nil
}

// ConfirmNuke prompts the user for confirmation before deleting all playlists.
// Returns true only if the user types exactly "y" or "Y".
func ConfirmNuke() bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("[CLEAN] WARNING: This will delete ALL playlists in Apple Music.\n[CLEAN] Are you sure? [y/N] ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y"
}
