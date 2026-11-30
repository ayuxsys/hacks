package main

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/hacks/subfind/model"
	sfModel "github.com/ayuxsys/hacks/subfuzz/pkg/model"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DatabaseConnection struct {
	*gorm.DB
}

func scanDatabase() {
	log.Info.Println("scanning postgres database")

	conn := ConnnectDB(os.Getenv("DB_URL"))
	must.Panic(conn.AutoMigrate(&sfModel.SubFuzz{}))

	log.Info.Println("fetching subfind table for total domains count")

	var totalDomainsCount int64
	if err := conn.Model(&model.SubFind{}).Count(&totalDomainsCount).Error; err != nil {
		log.Err.Fatal(err)
	}

	log.Info.Printf("found %d domains in the subfind table", int(totalDomainsCount))

	for id := 1; id <= int(totalDomainsCount); id++ {
		log.Info.Println("fetching domain id from subfind table", id)

		var subFind model.SubFind
		if err := conn.Select("*").Where("id=(?)", id).First(&subFind).Error; err != nil {
			log.Err.Printf("error fetching domain. id=%d: %v", id, err)
			continue
		}

		log.Info.Printf("fuzzing domain %q subs=%d", subFind.Domain, len(subFind.Subs))

		out := filepath.Join(os.TempDir(), rand.Text())
		defer must.Panic(os.Remove(out))

		if err := subfuzz(subFind.Subs, out); err != nil {
			log.Err.Printf("'subfuzz': %v", err)
			continue
		}

		fuzzedSubs := file.MustPathToSlice(out)
		log.Info.Printf("fuzzed_subs=%d, domain=%q", len(fuzzedSubs), subFind.Domain)

		if len(fuzzedSubs) == 0 {
			log.Warn.Println("no subdomains found :(")
		}

		err := conn.Save(&sfModel.SubFuzz{
			Domain: subFind.Domain,
			Subs:   strings.Join(fuzzedSubs, "\n"),
			Tag:    subFind.Tag,
		}).Error

		if err != nil {
			log.Err.Printf("error save domain=%s: %v", subFind.Domain, err)
			continue
		}

		log.OK.Printf("saved domain=%q, subs=%d to table subfuzz", subFind.Domain, len(fuzzedSubs))
	}
}

func ConnnectDB(dsn string) *DatabaseConnection {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil {
		log.Err.Fatal(err)
	}
	return &DatabaseConnection{db}
}
