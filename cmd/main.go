package main

import (
	"flag"
	"fmt"
	"os"
)

// main entry point
func main() {

	var infile string
	var outfile string
	var mapfile string

	flag.StringVar(&infile, "infile", "", "input file")
	flag.StringVar(&outfile, "outfile", "", "outfile file")
	flag.StringVar(&mapfile, "mapfile", "", "the ID mapping file")
	flag.Parse()

	// check the must have's
	if len(infile) == 0 || len(outfile) == 0 || len(mapfile) == 0 {
		flag.PrintDefaults()
		os.Exit(1)
	}

	idmap, err := loadMapping(mapfile)
	if err != nil {
		fmt.Printf("ERROR: terminating with '%s'\n", err.Error())
		os.Exit(1)
	}

	stats, err := loadLegacyStatistics(infile)
	if err != nil {
		fmt.Printf("ERROR: terminating with '%s'\n", err.Error())
		os.Exit(1)
	}

	err = writeStatsCsv(stats, idmap, outfile)
	if err != nil {
		fmt.Printf("ERROR: terminating with '%s'\n", err.Error())
		os.Exit(1)
	}

	fmt.Printf("INFO: terminate normally\n")
}

//
// end of file
//
