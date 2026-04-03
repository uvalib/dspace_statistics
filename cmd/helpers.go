//
//
//

package main

import (
	"fmt"
	"os"
	"strings"
)

func loadMapping(mapfile string) (map[string]string, error) {

	lines, err := readFile(mapfile)
	if err != nil {
		return nil, err
	}

	idmap := make(map[string]string)
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		parts := strings.Split(line, " ")
		if len(parts) != 2 {
			fmt.Printf("WARNING: ignoring badly formatted id map entry [%s]\n", line)
			continue
		}

		legacyId := strings.TrimSpace(parts[0])
		newId := strings.TrimSpace(parts[1])

		idmap[legacyId] = newId
	}
	return idmap, nil
}

func loadLegacyStatistics(infile string) ([]LegacyStats, error) {

	lines, err := readFile(infile)
	if err != nil {
		return nil, err
	}

	stats := make([]LegacyStats, 0)
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		s, err := decodeLegacy(line)
		if err != nil {
			return nil, err
		}
		stats = append(stats, *s)
	}
	return stats, nil
}

func readFile(path string) ([]string, error) {

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Split(string(content), "\n"), nil
}

//
// end of file
//
