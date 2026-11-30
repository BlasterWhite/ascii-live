// Command export-frames dumps the animations in frames.FrameMap to JSON so the
// static browser edition in ./docs can play the exact same frames the curl
// server streams. It also writes a small landing page per animation, so that
// /<name> deep-links into the viewer the way /<name> streams from the server.
//
// Next to each JSON payload it writes a .stream file for the Cloudflare Worker
// in ./worker, which plays animations to curl on the Pages domain: every frame
// already wrapped exactly as main.go writes it (clear screen, frame, newline),
// separated by a NUL byte. The Worker only has to split on that byte, which
// keeps it well inside the free plan's CPU budget even for the largest files.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/BlasterWhite/ascii-live/frames"
)

type animation struct {
	Name   string   `json:"name"`
	Sleep  int64    `json:"sleep"`
	Frames []string `json:"frames"`
}

type indexEntry struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Stream  string `json:"stream"`
	Preview string `json:"preview"`
	Length  int    `json:"length"`
	Sleep   int64  `json:"sleep"`
	// Size of the animation's bounding box in characters, so the page can
	// scale it before downloading any frames.
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// A few frames for the gallery thumbnails, small enough that a page full of
// them stays light: the whole animation when it fits, otherwise a contiguous
// run from its middle.
type preview struct {
	Sleep  int64    `json:"sleep"`
	Frames []string `json:"frames"`
}

const (
	previewMaxFrames = 24
	previewMaxBytes  = 64 << 10
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// Deep-link page for a single animation. Pages has no routing, so /<name>/
// is a real directory holding a page that hands off to the viewer.
var linkPage = template.Must(template.New("link").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>ascii-live // {{.}}</title>
<link rel="canonical" href="../?a={{.}}">
<meta http-equiv="refresh" content="0; url=../?a={{.}}">
<p>Opening the <a href="../?a={{.}}">{{.}}</a> animation&hellip;</p>
<p>Or stream it in a terminal: <code>curl ascii.guezennec.dev/{{.}}</code></p>
`))

func main() {
	out := flag.String("out", "docs/frames", "directory to write the JSON frame data into")
	links := flag.String("links", "docs", "directory to write per-animation deep-link pages into (empty to skip)")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	names := make([]string, 0, len(frames.FrameMap))
	for name := range frames.FrameMap {
		names = append(names, name)
	}
	sort.Strings(names)

	// Several names in the FrameMap are aliases of the same animation
	// (bnr/batman-running, knot/torus-knot, ...). Write the payload once and
	// point every alias at the same file.
	files := map[string]string{}
	index := make([]indexEntry, 0, len(names))

	for _, name := range names {
		source := frames.FrameMap[name]
		length := source.GetLength()
		if length == 0 {
			// Generated at request time (e.g. "clock"), nothing to export.
			continue
		}

		sleep := source.GetSleep().Milliseconds()
		list := make([]string, length)
		for i := 0; i < length; i++ {
			list[i] = source.GetFrame(i)
		}

		for i, frame := range list {
			if strings.ContainsRune(frame, 0) {
				fmt.Fprintf(os.Stderr, "%s: frame %d contains a NUL byte, which the .stream format uses as a separator\n", name, i)
				os.Exit(1)
			}
		}

		key := fmt.Sprintf("%d:%d:%s:%s", length, sleep, list[0], list[length-1])
		cols, rows := bounds(list)
		file, seen := files[key]
		if !seen {
			file = name + ".json"
			data, err := json.Marshal(animation{Name: name, Sleep: sleep, Frames: list})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if err := os.WriteFile(filepath.Join(*out, file), data, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if err := writeStream(filepath.Join(*out, streamName(file)), list); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if err := writePreview(filepath.Join(*out, previewName(file)), list, sleep); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			files[key] = file
		}

		index = append(index, indexEntry{
			Name: name, File: file, Stream: streamName(file), Preview: previewName(file),
			Length: length, Sleep: sleep, Cols: cols, Rows: rows,
		})

		if *links != "" {
			if err := writeLinkPage(*links, name); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}

	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*out, "index.json"), data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Everything this command writes is generated, so keep docs/.gitignore in
	// sync rather than asking anyone to maintain the list by hand.
	if *links != "" {
		ignore := []string{"# Generated by `go run ./cmd/export-frames` - do not edit.", filepath.Base(*out) + "/"}
		for _, entry := range index {
			ignore = append(ignore, entry.Name+"/")
		}
		body := strings.Join(ignore, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(*links, ".gitignore"), []byte(body), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	fmt.Printf("exported %d animations (%d payload files) to %s\n", len(index), len(files), *out)
}

// Must match what main.go writes around every frame.
const clearScreen = "\033[2J\033[H"

func streamName(jsonFile string) string {
	return strings.TrimSuffix(jsonFile, ".json") + ".stream"
}

func writeStream(path string, list []string) error {
	var b strings.Builder
	for i, frame := range list {
		if i > 0 {
			b.WriteByte(0)
		}
		b.WriteString(clearScreen + frame + "\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func previewName(jsonFile string) string {
	return strings.TrimSuffix(jsonFile, ".json") + ".preview.json"
}

// bounds measures the widest line and the tallest frame once colour codes and
// trailing blanks are stripped.
func bounds(list []string) (int, int) {
	cols, rows := 1, 1
	for _, frame := range list {
		lines := strings.Split(strings.TrimRight(ansi.ReplaceAllString(frame, ""), " \t\r\n"), "\n")
		if len(lines) > rows {
			rows = len(lines)
		}
		for _, line := range lines {
			if n := len([]rune(strings.TrimRight(line, " \t\r"))); n > cols {
				cols = n
			}
		}
	}
	return cols, rows
}

func writePreview(path string, list []string, sleep int64) error {
	count := len(list)
	if count > previewMaxFrames {
		count = previewMaxFrames
	}
	for {
		start := (len(list) - count) / 2
		data, err := json.Marshal(preview{Sleep: sleep, Frames: list[start : start+count]})
		if err != nil {
			return err
		}
		if len(data) <= previewMaxBytes || count == 1 {
			return os.WriteFile(path, data, 0o644)
		}
		count /= 2
	}
}

func writeLinkPage(dir, name string) error {
	target := filepath.Join(dir, name)
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	file, err := os.Create(filepath.Join(target, "index.html"))
	if err != nil {
		return err
	}
	defer file.Close()
	return linkPage.Execute(file, name)
}
