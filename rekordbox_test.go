package main

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleXML = `<?xml version="1.0" encoding="UTF-8"?>
<DJ_PLAYLISTS Version="1.0.0">
  <PRODUCT Name="rekordbox" Version="6.0.0" Company="PioneerDJ"/>
  <COLLECTION Entries="3">
    <TRACK TrackID="1" Name="Track One" Artist="Artist A" Album="Album X" Kind="MP3 File" Size="1234567" TotalTime="240" Location="file://localhost/Users/test/Music/track1.mp3"/>
    <TRACK TrackID="2" Name="Track Two" Artist="Artist B" Album="Album Y" Kind="WAV File" Size="2345678" TotalTime="320" Location="file://localhost/Users/test/Music/track2.wav"/>
    <TRACK TrackID="3" Name="Track Three" Artist="Artist C" Album="" Kind="AIFF File" Size="3456789" TotalTime="180" Location="file://localhost/Users/test/Music/track3.aiff"/>
  </COLLECTION>
  <PLAYLISTS>
    <NODE Type="0" Name="Playlists">
      <NODE Type="1" Name="Test Playlist" Entries="2">
        <TRACK Key="1"/>
        <TRACK Key="2"/>
      </NODE>
      <NODE Type="0" Name="Folder">
        <NODE Type="1" Name="Nested Playlist" Entries="1">
          <TRACK Key="3"/>
        </NODE>
      </NODE>
    </NODE>
  </PLAYLISTS>
</DJ_PLAYLISTS>`

func writeTestXML(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.xml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test XML: %v", err)
	}
	return path
}

func TestReadRekordboxXML(t *testing.T) {
	path := writeTestXML(t, sampleXML)
	rx, err := ReadRekordboxXML(path)
	if err != nil {
		t.Fatalf("ReadRekordboxXML failed: %v", err)
	}

	if rx.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", rx.Version)
	}
	if rx.Product.Name != "rekordbox" {
		t.Errorf("expected product name rekordbox, got %s", rx.Product.Name)
	}

	if len(rx.Collection.Tracks) != 3 {
		t.Fatalf("expected 3 tracks, got %d", len(rx.Collection.Tracks))
	}

	track := rx.Collection.Tracks[0]
	if track.TrackID != 1 || track.Name != "Track One" || track.Artist != "Artist A" {
		t.Errorf("track 1 mismatch: %+v", track)
	}
	if track.Location != "file://localhost/Users/test/Music/track1.mp3" {
		t.Errorf("expected file://localhost/... location, got %s", track.Location)
	}

	if len(rx.Playlists.Nodes) != 1 {
		t.Fatalf("expected 1 root playlist node, got %d", len(rx.Playlists.Nodes))
	}

	root := rx.Playlists.Nodes[0]
	if root.Type != 0 || root.Name != "Playlists" {
		t.Errorf("root node should be folder named Playlists, got Type=%d Name=%s", root.Type, root.Name)
	}

	if len(root.Nodes) != 2 {
		t.Fatalf("expected 2 child nodes under Playlists, got %d", len(root.Nodes))
	}

	pl := root.Nodes[0]
	if pl.Type != 1 || pl.Name != "Test Playlist" || pl.Entries != 2 {
		t.Errorf("playlist node mismatch: %+v", pl)
	}
	if len(pl.Tracks) != 2 {
		t.Errorf("expected 2 track refs, got %d", len(pl.Tracks))
	}

	folder := root.Nodes[1]
	if folder.Type != 0 || folder.Name != "Folder" {
		t.Errorf("folder node mismatch: %+v", folder)
	}
	if len(folder.Nodes) != 1 {
		t.Fatalf("expected 1 child in folder, got %d", len(folder.Nodes))
	}
	if folder.Nodes[0].Name != "Nested Playlist" {
		t.Errorf("expected Nested Playlist, got %s", folder.Nodes[0].Name)
	}
}

func TestReadRekordboxXMLEmptyCollection(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<DJ_PLAYLISTS Version="1.0.0">
  <PRODUCT Name="rekordbox" Version="6.0.0" Company="PioneerDJ"/>
  <COLLECTION Entries="0"/>
  <PLAYLISTS/>
</DJ_PLAYLISTS>`
	path := writeTestXML(t, xml)
	rx, err := ReadRekordboxXML(path)
	if err != nil {
		t.Fatalf("ReadRekordboxXML failed: %v", err)
	}
	if len(rx.Collection.Tracks) != 0 {
		t.Errorf("expected 0 tracks, got %d", len(rx.Collection.Tracks))
	}
	if len(rx.Playlists.Nodes) != 0 {
		t.Errorf("expected 0 playlist nodes, got %d", len(rx.Playlists.Nodes))
	}
}

func TestReadRekordboxXMLInvalidFile(t *testing.T) {
	_, err := ReadRekordboxXML("/nonexistent/path.xml")
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
}

func TestReadRekordboxXMLMalformed(t *testing.T) {
	path := writeTestXML(t, "not valid xml")
	_, err := ReadRekordboxXML(path)
	if err == nil {
		t.Fatal("expected error for malformed XML, got nil")
	}
}

func TestFlattenPlaylistsFlat(t *testing.T) {
	trackMap := map[int]string{
		1: "file://localhost/path/a.mp3",
		2: "file://localhost/path/b.mp3",
	}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 1, Name: "House", Entries: 2, Tracks: []KeyRef{{Key: 1}, {Key: 2}}},
			{Type: 1, Name: "Techno", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, nil)
	if len(result) != 2 {
		t.Fatalf("expected 2 playlists, got %d", len(result))
	}
	if result[0].Name != "House" || len(result[0].Paths) != 2 {
		t.Errorf("House playlist mismatch: %+v", result[0])
	}
	if result[1].Name != "Techno" || len(result[1].Paths) != 1 {
		t.Errorf("Techno playlist mismatch: %+v", result[1])
	}
}

func TestFlattenPlaylistsNestedFolders(t *testing.T) {
	trackMap := map[int]string{
		1: "file://localhost/path/a.mp3",
	}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 0, Name: "Genre", Nodes: []Node{
				{Type: 1, Name: "House", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
				{Type: 0, Name: "Subgenre", Nodes: []Node{
					{Type: 1, Name: "Deep House", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
				}},
			}},
			{Type: 1, Name: "Favorites", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, nil)
	if len(result) != 3 {
		t.Fatalf("expected 3 playlists, got %d", len(result))
	}

	if result[0].Name != "Genre / House" {
		t.Errorf("expected 'Genre / House', got '%s'", result[0].Name)
	}
	if result[1].Name != "Genre / Subgenre / Deep House" {
		t.Errorf("expected 'Genre / Subgenre / Deep House', got '%s'", result[1].Name)
	}
	if result[2].Name != "Favorites" {
		t.Errorf("expected 'Favorites', got '%s'", result[2].Name)
	}
}

func TestFlattenPlaylistsWhitelist(t *testing.T) {
	trackMap := map[int]string{1: "file://localhost/path/a.mp3"}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 1, Name: "House", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
			{Type: 1, Name: "Techno", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
			{Type: 1, Name: "DnB", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
		}},
	}

	whitelist := map[string]bool{"House": true, "DnB": true}
	result := FlattenPlaylists(nodes, trackMap, whitelist)
	if len(result) != 2 {
		t.Fatalf("expected 2 playlists, got %d", len(result))
	}
	if result[0].Name != "House" || result[1].Name != "DnB" {
		t.Errorf("expected House and DnB, got %+v", result)
	}
}

func TestFlattenPlaylistsEmptyWhitelist(t *testing.T) {
	trackMap := map[int]string{1: "file://localhost/path/a.mp3"}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 1, Name: "House", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, map[string]bool{})
	if len(result) != 1 {
		t.Fatalf("expected 1 playlist with empty whitelist (all pass), got %d", len(result))
	}
}

func TestFlattenPlaylistsMissingTrackID(t *testing.T) {
	trackMap := map[int]string{1: "file://localhost/path/a.mp3"}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 1, Name: "House", Entries: 2, Tracks: []KeyRef{{Key: 1}, {Key: 999}}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 playlist, got %d", len(result))
	}
	if len(result[0].Paths) != 1 {
		t.Errorf("expected 1 path (missing 999 excluded), got %d", len(result[0].Paths))
	}
}

func TestFlattenPlaylistsRootNamedOther(t *testing.T) {
	trackMap := map[int]string{
		1: "file://localhost/path/a.mp3",
	}

	nodes := []Node{
		{Type: 0, Name: "ROOT", Nodes: []Node{
			{Type: 1, Name: "House", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
			{Type: 0, Name: "World", Nodes: []Node{
				{Type: 1, Name: "Eurodance", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
			}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, nil)
	if len(result) != 2 {
		t.Fatalf("expected 2 playlists, got %d", len(result))
	}
	if result[0].Name != "House" {
		t.Errorf("expected 'House', got '%s'", result[0].Name)
	}
	if result[1].Name != "World / Eurodance" {
		t.Errorf("expected 'World / Eurodance', got '%s'", result[1].Name)
	}
}

func TestFlattenPlaylistsSkipsEmpty(t *testing.T) {
	trackMap := map[int]string{1: "file://localhost/path/a.mp3"}

	nodes := []Node{
		{Type: 0, Name: "Playlists", Nodes: []Node{
			{Type: 1, Name: "HasTracks", Entries: 1, Tracks: []KeyRef{{Key: 1}}},
			{Type: 1, Name: "NoTracks", Entries: 2, Tracks: []KeyRef{{Key: 999}, {Key: 888}}},
		}},
	}

	result := FlattenPlaylists(nodes, trackMap, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 playlist (empty one skipped), got %d", len(result))
	}
	if result[0].Name != "HasTracks" {
		t.Errorf("expected 'HasTracks', got '%s'", result[0].Name)
	}
}

func TestFlattenPlaylistsEmptyNodes(t *testing.T) {
	result := FlattenPlaylists(nil, map[int]string{}, nil)
	if len(result) != 0 {
		t.Errorf("expected 0 playlists for nil nodes, got %d", len(result))
	}

	result = FlattenPlaylists([]Node{}, map[int]string{}, nil)
	if len(result) != 0 {
		t.Errorf("expected 0 playlists for empty nodes, got %d", len(result))
	}
}
