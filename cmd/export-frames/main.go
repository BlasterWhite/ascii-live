// Command export-frames dumps the animations in frames.FrameMap to JSON so the
// static browser edition in ./docs can play the exact same frames the curl
// server streams.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BlasterWhite/ascii-live/frames"
)

type animation struct {
	Name   string   `json:"name"`
	Sleep  int64    `json:"sleep"`
	Frames []string `json:"frames"`
}

type indexEntry struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Length int    `json:"length"`
	Sleep  int64  `json:"sleep"`
}

func main() {
	out := flag.String("out", "docs/frames", "directory to write the JSON frame data into")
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

		key := fmt.Sprintf("%d:%d:%s:%s", length, sleep, list[0], list[length-1])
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
			files[key] = file
		}

		index = append(index, indexEntry{Name: name, File: file, Length: length, Sleep: sleep})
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

	fmt.Printf("exported %d animations (%d payload files) to %s\n", len(index), len(files), *out)
}
