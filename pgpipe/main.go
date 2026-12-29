package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/ayuxsys/hacks/pgpipe/pkg/pgpipe"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	forgeinKey = 0
	tags       string
)

func init() {
	godotenv.Load(".env")
	log.SetFlags(log.Lshortfile | log.Ldate | log.Ltime)
}

func main() {
	// parse flags and load config
	schemaPath := pflag.StringP("schema", "s", "", "path to the schema config file to use")
	pflag.StringVar(&tags, "tags", "", "tags to save (inserted in tags column. use comma seperated tags)")
	pflag.IntVarP(&forgeinKey, "fid", "k", forgeinKey, "forgein key id (inserted in forgein key column from the provided config)")

	pflag.Parse()

	schema := pgpipe.LoadSchema(*schemaPath)

	if err := schema.Validate(); err != nil {
		log.Fatalf("failed to validate config=%+v: %v", schema, err)
	}

	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		log.Fatal("DB_URL is required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	createTable := fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS "%s" (
            "%s" TEXT UNIQUE,
            "%s" INT,
            tags TEXT
        )`,
		schema.Table,
		schema.Column,
		schema.ForeignKeyColumn,
	)

	if err := db.Exec(createTable).Error; err != nil {
		log.Fatal(err)
	}

	fi, err := os.Stdin.Stat()
	if err != nil {
		panic(err)
	}
	if (fi.Mode() & os.ModeCharDevice) != 0 {
		log.Fatal("no input provided")
	}

	var rows []map[string]any

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			rows = append(rows, map[string]any{
				schema.Column:           line,
				schema.ForeignKeyColumn: forgeinKey,
				"tags":                  tags,
			})
		}
	}

	err = db.Table(schema.Table).Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(&rows).Error

	if err != nil {
		log.Fatalf("insert data: %v", err)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
