//
//
//

package main

import (
	"fmt"
	"github.com/google/uuid"
	"os"
	"strings"
)

// isBot,statistics_type,scopeId,ip,query,dns,userAgent,type,referrer,uid,rpp,owningItem,scopeType,sortOrder,bundleName,sortBy,id,time,page,epersonid,owningComm,owningColl
// from statistics CSV
var header = "isBot,statistics_type,scopeId,ip,query,dns,userAgent,type,referrer,uid,rpp,owningItem,scopeType,sortOrder,bundleName,sortBy,id,time,page,epersonid,owningComm,owningColl"

const (
	isBot = iota
	statistics_type
	scopeId
	ip
	query
	dns
	userAgent
	theType
	referrer
	uid
	rpp
	owningItem
	scopeType
	sortOrder
	bundleName
	sortBy
	id
	theTime
	page
	epersonid
	owningComm
	owningColl

	fieldCount
)

func writeStatsCsv(stats []LegacyStats, idmap map[string]string, outfile string) error {

	file, err := os.OpenFile(outfile, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// write the header, the importer needs this
	if _, err := file.WriteString(header + "\n"); err != nil {
		return err
	}

	count := 0
	for _, stat := range stats {
		// ignore file statistics for now
		if len(stat.FileId) != 0 {
			fmt.Printf("WARNING: ignoring file statistics for now\n")
			continue
		}

		// find the mapping to the new ID and ignore if we cannot find it
		newId := idmap[stat.WorkId]
		if len(newId) == 0 {
			fmt.Printf("WARNING: cannot find mapping for [%s], ignoring\n", stat.WorkId)
			continue
		}

		rec := make([]string, fieldCount)

		rec[isBot] = "false"
		rec[statistics_type] = "view"
		rec[userAgent] = "Imported from legacy system"
		rec[theType] = "5" // a guess
		rec[uid] = uuid.NewString()
		rec[id] = newId
		rec[theTime] = stat.Created

		if _, err := file.WriteString(strings.Join(rec, ",") + "\n"); err != nil {
			return err
		}
		count++
	}

	fmt.Printf("INFO: written %d records to [%s]\n", count, outfile)
	return nil
}

//
// end of file
//
