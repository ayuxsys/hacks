package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	godotenv.Load(".env")
	log.SetFlags(log.Lshortfile | log.Ldate | log.Ltime)
}

func main() {
	var table, column, tags string
	var forgeinKeyID int

	pflag.StringVarP(&table, "table", "t", "", "table name")
	pflag.IntVar(&forgeinKeyID, "fid", 0, "forgein key id")
	pflag.StringVarP(&column, "column", "c", "", "column name")
	pflag.StringVar(&tags, "tags", "", "comma seperated tags")

	pflag.Parse()

	if table == "" || column == "" {
		log.Fatal("table or column name is missing")
	}

	valid := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

	if !valid.MatchString(table) || !valid.MatchString(column) {
		log.Fatal("Invalid table or column name")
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
            id BIGSERIAL PRIMARY KEY,
            fid INT,
            "%s" TEXT UNIQUE,
            tags TEXT UNIQUE
        )`,
		table,
		column,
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
				column: line,
				"fid":  forgeinKeyID,
				"tags": tags,
			})
		}
	}

	err = db.Table(table).Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(&rows).Error

	if err != nil {
		log.Fatalf("insert data: %v", err)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
