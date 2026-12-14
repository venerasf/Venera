package pacman

import (
	"database/sql"
	"fmt"
	"venera/internal/db"
	"venera/internal/utils"
)

func DownloadScript(dbc *db.DBDef, pack Pack, vnrhome string, i int) int {
	target := pack.Target[i]
	stored, err := SelectScript(dbc, target)
	switch err {
	case nil:
		if target.Hash == stored.Hash || target.Version == stored.Version {
			utils.PrintAlert(target.Script + " is up to date!")
			return 0
		}
		if target.Version < stored.Version {
			return 3
		}
	case sql.ErrNoRows:
		// First installation.
	default:
		utils.PrintErr(err)
		return 3
	}

	updating := err == nil
	data, err := DownloadData(target.Path)
	if err != nil {
		utils.PrintErr(err)
		return 3
	}
	return installDownloadedScript(dbc, vnrhome, target, data, updating)
}

func installDownloadedScript(dbc *db.DBDef, root string, target Target, data []byte, updating bool) int {
	if !VerifySignatureScript(data, target.Hash) {
		utils.PrintErr(target.Script + ": SHA-256 checksum mismatch")
		return 3
	}
	var err error
	if updating {
		err = UpdateScript(dbc, target)
	} else {
		err = RegisterScript(dbc, target)
	}
	if err != nil {
		return 3
	}
	if installer(data, root, target.Script) == 3 {
		return 3
	}
	if updating {
		utils.PrintSuccs(fmt.Sprintf("%s updated to %.2f.", target.Script, target.Version))
	} else {
		utils.PrintSuccs(target.Script + " installed.")
	}
	return 0
}
