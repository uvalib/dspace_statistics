//
//
//

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
)

// isBot,statistics_type,scopeId,ip,query,dns,userAgent,type,referrer,uid,rpp,owningItem,scopeType,sortOrder,bundleName,sortBy,id,time,page,epersonid,owningComm,owningColl
// from statistics CSV
//var header = "isBot,statistics_type,scopeId,ip,query,dns,userAgent,type,referrer,uid,rpp,owningItem,scopeType,sortOrder,bundleName,sortBy,id,time,page,epersonid,owningComm,owningColl"

var header = "statistics_type,userAgent,type,uid,owningItem,id,time"

const (
	statistics_type = iota
	//	isBot
	//	scopeId
	//	ip
	//	query
	//	dns
	userAgent
	theType
	//	referrer
	uid
	//	rpp
	owningItem
	//	scopeType
	//	sortOrder
	//	bundleName
	//	sortBy
	id
	theTime
	//	page
	//	epersonid
	//	owningComm
	//	owningColl

	fieldCount
)

func writeStatsCsv(stats []LegacyStats, mtype string, idmap map[string]string, outfile string) error {

	file, err := os.OpenFile(outfile, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// write the header, the importer needs this
	if _, err := file.WriteString(header + "\n"); err != nil {
		return err
	}

	total := 0
	for _, stat := range stats {

		count := 0
		var newId string
		var owningId string

		// file views
		if len(stat.WorkId) != 0 {
			newId = idmap[stat.WorkId]
			if len(newId) == 0 {
				fmt.Printf("WARNING: cannot find mapping for WorkId [%s], ignoring\n", stat.WorkId)
				continue
			}
			count = stat.Views
		}

		// file downloads
		if len(stat.FileId) != 0 {
			newId = idmap[stat.FileId]
			if len(newId) == 0 {
				fmt.Printf("WARNING: cannot find mapping for FileId [%s], ignoring\n", stat.FileId)
				continue
			}
			count = stat.Downloads

			// downloads need an owning item connection
			parts := strings.Split(newId, "|")
			newId = parts[0]
			if len(parts) == 2 {
				owningId = parts[1]
			}
		}

		rec := make([]string, fieldCount)

		//		rec[isBot] = "false"
		rec[statistics_type] = "view"
		rec[userAgent] = "Imported from legacy system"
		rec[theType] = mtype
		rec[id] = newId
		rec[owningItem] = owningId
		rec[theTime] = stat.Created

		for ix := 0; ix < count; ix++ {
			rec[uid] = uuid.NewString()
			if _, err := file.WriteString(strings.Join(rec, ",") + "\n"); err != nil {
				return err
			}
			total++
		}
	}

	fmt.Printf("INFO: written %d records to [%s]\n", total, outfile)
	return nil
}

//
// end of file
//
