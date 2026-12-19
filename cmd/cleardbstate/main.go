// cleardbstate: one-shot tool to reset blockbook's internalState.DbState from
// DbStateInconsistent (2) to DbStateClosed (0) so blockbook can restart after
// an unclean shutdown.  Build and run inside the blockbook builder container.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"

	"github.com/linxGnu/grocksdb"
)

func main() {
	datadir := flag.String("datadir", "", "blockbook -datadir (parent of rocksdb/)")
	flag.Parse()
	if *datadir == "" {
		log.Fatal("usage: cleardbstate -datadir /path/to/blockbook/data")
	}

	dbPath := *datadir

	cfNames := []string{
		"default", "height", "addresses", "blockTxs", "transactions", "fiatRates",
		"addressBalance", "txAddresses", "blockFilter",
	}

	opts := grocksdb.NewDefaultOptions()
	cfOpts := make([]*grocksdb.Options, len(cfNames))
	for i := range cfOpts {
		cfOpts[i] = grocksdb.NewDefaultOptions()
	}

	db, cfh, err := grocksdb.OpenDbColumnFamilies(opts, dbPath, cfNames, cfOpts)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	ro := grocksdb.NewDefaultReadOptions()
	wo := grocksdb.NewDefaultWriteOptions()
	defer ro.Destroy()
	defer wo.Destroy()

	val, err := db.GetCF(ro, cfh[0], []byte("internalState"))
	if err != nil {
		log.Fatalf("get internalState: %v", err)
	}
	defer val.Free()

	data := val.Data()
	if len(data) == 0 {
		log.Fatal("internalState key not found in DB")
	}

	var state map[string]interface{}
	if err := json.Unmarshal(data, &state); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	current := state["dbState"]
	fmt.Printf("current dbState = %v\n", current)

	if current == float64(0) {
		fmt.Println("already DbStateClosed (0) — nothing to do")
		return
	}

	state["dbState"] = float64(0)
	newData, err := json.Marshal(state)
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}

	if err := db.PutCF(wo, cfh[0], []byte("internalState"), newData); err != nil {
		log.Fatalf("put internalState: %v", err)
	}

	fmt.Printf("internalState.dbState reset to 0 (DbStateClosed) — blockbook can now start\n")
}
