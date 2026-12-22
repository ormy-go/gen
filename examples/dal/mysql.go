package dal

import (
	"fmt"
	"strings"

	"github.com/ormy-go/mysql"
	"github.com/ormy-go/ormy"
	"github.com/ormy-go/sqlite"
)

var DB *ormy.DB

func ConnectDB(dsn string) (db *ormy.DB) {
	var err error

	if strings.HasSuffix(dsn, "sqlite.db") {
		db, err = ormy.Open(sqlite.Open(dsn), &ormy.Config{})
	} else {
		db, err = ormy.Open(mysql.Open(dsn))
	}

	if err != nil {
		panic(fmt.Errorf("connect db fail: %w", err))
	}

	return db
}
