package oidcprovider

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// inTx runs change in a transaction, and again when MariaDB ended it because of
// another one (1213 deadlock, 1020 changed since read): nothing was written then.
// db must not be inside a transaction already.
func inTx(db *gorm.DB, change func(tx *gorm.DB) error) error {
	const tries = 10
	for try := 1; ; try++ {
		err := db.Transaction(change)
		var refused *mysql.MySQLError
		if !errors.As(err, &refused) || (refused.Number != 1213 && refused.Number != 1020) || try == tries {
			return err
		}
		time.Sleep(rand.N(time.Duration(try) * 5 * time.Millisecond))
	}
}
