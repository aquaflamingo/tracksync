package main

import (
	"encoding/xml"
	"io/ioutil"
)

type RekordboxXML struct {
	XMLName    xml.Name   `xml:"DJ_PLAYLISTS"`
	Version    string     `xml:"Version,attr"`
	Product    Product    `xml:"PRODUCT"`
	Collection Collection `xml:"COLLECTION"`
	Playlists  Playlists  `xml:"PLAYLISTS"`
}

type Product struct {
	Name    string `xml:"Name,attr"`
	Version string `xml:"Version,attr"`
	Company string `xml:"Company,attr"`
}

type Collection struct {
	Entries int        `xml:"Entries,attr"`
	Tracks  []XmlTrack `xml:"TRACK"`
}

type XmlTrack struct {
	TrackID   int     `xml:"TrackID,attr"`
	Name      string  `xml:"Name,attr"`
	Artist    string  `xml:"Artist,attr"`
	Album     string  `xml:"Album,attr"`
	Genre     string  `xml:"Genre,attr"`
	Kind      string  `xml:"Kind,attr"`
	Size      int64   `xml:"Size,attr"`
	TotalTime int     `xml:"TotalTime,attr"` // in seconds
	Rate      int     `xml:"Rate,attr,omitempty"`
	Location  string  `xml:"Location,attr"` // file://localhost/path
	Bpm       float64 `xml:"Bpm,attr,omitempty"`
	Comments  string  `xml:"Comments,attr,omitempty"`
	PlayCount int     `xml:"PlayCount,attr,omitempty"`
}

type Playlists struct {
	Nodes []Node `xml:"NODE"`
}

type Node struct {
	Type    int      `xml:"Type,attr"` // 0: folder, 1: playlist
	Name    string   `xml:"Name,attr"`
	Entries int      `xml:"Entries,attr,omitempty"`
	Nodes   []Node   `xml:"NODE,omitempty"`
	Tracks  []KeyRef `xml:"TRACK,omitempty"`
}

type KeyRef struct {
	Key int `xml:"Key,attr"`
}

// FlattenPlaylists walks a tree of playlist/folder Nodes and returns a flat
// list of SyncPlaylistInput. Folders prefix child playlist names with their
// path. Whitelist filters by leaf playlist name (not full prefixed name).
// The top-level node (depth 0) is treated as a Rekordbox XML container and
// its name is not included in any flattened names.
func FlattenPlaylists(nodes []Node, trackMap map[int]string, whitelist map[string]bool) []SyncPlaylistInput {
	var result []SyncPlaylistInput

	var walk func(node Node, parentPrefix string, depth int)
	walk = func(node Node, parentPrefix string, depth int) {
		currentName := node.Name
		if parentPrefix != "" {
			currentName = parentPrefix + " / " + node.Name
		}

		if node.Type == 1 { // Playlist
			if len(whitelist) > 0 && !whitelist[node.Name] {
				return
			}
			var paths []string
			for _, ref := range node.Tracks {
				if path, ok := trackMap[ref.Key]; ok {
					paths = append(paths, path)
				}
			}
			if len(paths) == 0 {
				return
			}
			result = append(result, SyncPlaylistInput{
				Name:  currentName,
				Paths: paths,
			})
		} else if node.Type == 0 { // Folder
			var nextPrefix string
			if depth == 0 {
				nextPrefix = ""
			} else {
				nextPrefix = currentName
			}
			for _, child := range node.Nodes {
				walk(child, nextPrefix, depth+1)
			}
		}
	}

	for _, rootNode := range nodes {
		walk(rootNode, "", 0)
	}

	return result
}

// ReadRekordboxXML reads and decodes a Rekordbox XML collection file.
func ReadRekordboxXML(filePath string) (*RekordboxXML, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var rx RekordboxXML
	if err := xml.Unmarshal(data, &rx); err != nil {
		return nil, err
	}

	return &rx, nil
}
