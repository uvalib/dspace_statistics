//
//
//

package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type LegacyStats struct {
	Id      int       `json:"id"`
	Date    time.Time `json:"date"`
	Created string    `json:"created_at"`
	Updated string    `json:"updated_at"`

	// some records have this
	Downloads int    `json:"downloads"`
	FileId    string `json:"file_id"`

	// others have this
	Views  int    `json:"work_views"`
	WorkId string `json:"work_id"`
}

func decodeLegacy(line string) (*LegacyStats, error) {

	ls := LegacyStats{}
	err := json.Unmarshal([]byte(line), &ls)
	if err != nil {
		fmt.Printf("ERROR: json.Unmarshal() failed (%s)\n", err.Error())
		return nil, err
	}

	return &ls, nil
}

//
// end of file
//
