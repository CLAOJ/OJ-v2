// Command migrate-v1-totp moves v1 2FA keys into v2 TOTP devices (one-shot,
// idempotent). Needs the backend's env: DB, SECRET_KEY and V1_SECRET_KEY.
package main

import (
	"log"

	v2 "github.com/CLAOJ/claoj/api/v2"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
)

func main() {
	config.Load()
	db.Connect()
	n, err := v2.MigrateV1TOTP()
	log.Printf("created %d TOTP devices", n)
	if err != nil {
		log.Fatal(err)
	}
}
