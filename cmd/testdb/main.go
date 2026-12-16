// testdb manages only dedicated Playwright databases, never application data.
package main

import (
	"database/sql"
	"flag"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/infrastructure/envfile"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/infrastructure/mysql"
	"log"
	"os"
	"regexp"
)

func main() {
	envfile.MustLoad()
	drop := flag.Bool("drop", false, "drop this isolated E2E database")
	flag.Parse()
	name := os.Getenv("MYSQL_DATABASE")
	if !regexp.MustCompile(`^paradise_e2e_[0-9]+_[0-9]+$`).MatchString(name) {
		log.Fatal("testdb only accepts paradise_e2e_<timestamp>_<pid> databases")
	}
	config := mysql.ConfigFromEnv()
	config.DBName = ""
	db, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// name is restricted to the dedicated ephemeral database format above.
	command := "CREATE DATABASE `" + name + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci" // #nosec G202 -- strict allowlist validation above
	if *drop {
		command = "DROP DATABASE IF EXISTS `" + name + "`" // #nosec G202 -- strict allowlist validation above
	}
	if _, err = db.Exec(command); err != nil { // #nosec G701 -- Only the validated, backtick-quoted E2E database identifier is interpolated.
		log.Fatal(err)
	}
}
