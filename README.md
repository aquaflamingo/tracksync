# tracksync

`tracksync` is a lightweight command-line tool written in Go that synchronizes playlist structures and track organizations from **Pioneer Rekordbox** to the macOS **Apple Music** / **iTunes** app. 

> [!WARNING]
> **Disclaimer (Use at your own risk):** This software is provided "as is", without warranty of any kind. Using this tool involves automated modifications to your music library. It is highly recommended to back up your music library before running any sync commands. The author takes no responsibility for any loss of data or corruption of your music library.

## How It Works

This tool reads your Rekordbox library safely via standard XML exports (`File > Export Collection in XML format`), avoiding direct writes to Rekordbox databases. To update Apple Music / iTunes, it automatically uses AppleScript (via macOS JavaScript for Automation/JXA) to import playlists and tracks directly into your music library.

---

## Features

- **Stateless & XML-driven**: Safe read-only parsing of your Rekordbox XML exports.
- **Automated AppleScript Integration**: Automatically commands iTunes / Apple Music via `osascript` to import tracks and build playlists.
- **Folder Hierarchy Flattening**: Re-creates Rekordbox folder paths by flattening nested playlists into a `Parent / Child / Playlist` format.
- **Dry-run Mode (`-dry-run`)**: Preview changes and verify matching files without modifying any iTunes/Apple Music database state.
- **Clean Sync Mode (`-clean`)**: Safely wipe existing playlists in iTunes/Apple Music before running a sync to prevent duplicates.
- **Playlist Whitelisting**: Optionally sync only a subset of your playlists.
- **Smart Validation**: Gracefully reports missing track files or incorrect file paths.

---

## Architecture

```
  Rekordbox XML (export)
           │
           ▼
     rekordbox.go    ──►  Parse XML into Go structs
           │
           ▼
       main.go       ──►  Flatten folder tree & apply whitelist
           │
           ▼
       music.go      ──►  Execute AppleScript / JXA via osascript
           │
           ▼
  Apple Music / iTunes
```

---

## Prerequisites

- **macOS** (scripting relies on macOS-native scripting APIs).
- **Apple Music** or **iTunes** app installed and logged in.
- **Rekordbox** (tested with Rekordbox 6+).
- **Go 1.18+** (if building from source).

---

## Installation & Setup

1. **Clone the repository** (or download the source files).
2. **Build the binary**:
   ```bash
   make build
   ```
   This generates a `tracksync` binary in the root directory.

---

## Configuration

Initialize a default configuration file in your current working directory:
```bash
./tracksync init
```
This generates a `tracksync.json` file:
```json
{
  "rekordbox_to_music": {
    "input_xml_path": "~/Music/rekordbox.xml",
    "playlist_whitelist": []
  }
}
```

### Configuration Options

- `input_xml_path`: Absolute path (or path beginning with `~`) to the Rekordbox XML exported file.
- `playlist_whitelist`: List of folder/playlist names to sync. If empty `[]`, **all** playlists from the XML export will be synced. Note that whitelist filtering is matched against the leaf playlist name.

---

## Usage

### 1. Export XML from Rekordbox
In Rekordbox, go to **File** > **Export Collection in XML format** and save it to the path defined in your `tracksync.json` (defaults to `~/Music/rekordbox.xml`).

### 2. Preview Sync (Dry Run)
Check what changes will be applied before modifying your Apple Music/iTunes library:
```bash
./tracksync rb2music -dry-run
```

### 3. Run Sync
Synchronize your Rekordbox playlists to Apple Music/iTunes:
```bash
./tracksync rb2music
```

### 4. Clean & Sync (Re-sync)
If you want to clear your existing Apple Music/iTunes playlists to ensure a clean sync without duplicates, run:
```bash
./tracksync rb2music -clean
```
*(You will be asked to confirm `[y/N]` before deletion begins.)*

---

## Development

A `Makefile` is included to simplify build and quality checks:

- `make test`: Run all unit tests.
- `make vet`: Run Go static analysis checks.
- `make fmt`: Auto-format all source code.
- `make clean`: Remove the compiled binary.
- `make all`: Format, vet, test, and build the binary.

---

## License

This project is licensed under the MIT License.

```text
MIT License

Copyright (c) 2026 Robert

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
