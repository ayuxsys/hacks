package main

import (
	"crypto/rand"
	"os"
	"path/filepath"

	"github.com/ayuxsys/hacks/subfind/model"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/slice"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DatabaseConnection struct {
	*gorm.DB
}

func scanDatabase() {
	log.Info.Println("scanning postgres database")
	if err := godotenv.Load(envPath); err != nil {
		log.Err.Printf("failed to load %q file: %v", envPath, err)
	}

	conn := ConnnectDB(os.Getenv("DB_URL"))
	var totalDomainsCount int64

	if err := conn.Model(&model.SubFind{}).Count(&totalDomainsCount).Error; err != nil {
		log.Err.Fatal(err)
	}

	log.Info.Printf("found %d domains in the databse", int(totalDomainsCount))

	for id := 1; id <= int(totalDomainsCount); id++ {
		log.Info.Println("fetching domain id", id)

		var s model.SubFind
		if err := conn.Select("*").Where("id=(?)", id).First(&s).Error; err != nil {
			log.Err.Printf("error fetching domain id=%d: %v", id, err)
			continue
		}

		log.Info.Printf("scanning domain %q subs=%d", s.Domain, len(s.Subs))

		out := filepath.Join(os.TempDir(), rand.Text())
		defer must.Panic(os.Remove(out))

		if err := subfuzz(s.Subs, out); err != nil {
			log.Err.Printf("'subfuzz': %v", err)
			continue
		}

		fuzzedSubs := file.MustPathToSlice(out)
		log.Info.Printf("fuzzed subs=%d, domain=%q", len(fuzzedSubs), s.Domain)

		finalSubs := slice.DeDupe(append(s.Subs, fuzzedSubs...))
		log.Info.Printf("final_subs=%d, domain=%q", len(finalSubs), s.Domain)

		// no new subdomains found through fuzzing nothing to do
		if len(finalSubs) == len(s.Subs) {
			log.Info.Println("no unique subdomains found :(")
			continue
		}

		s.Subs = finalSubs

		err := conn.Save(&s).Error

		if err != nil {
			log.Err.Printf("error pushing subdomains domain id=%d: %v", id, err)
			continue
		}

		log.OK.Printf("pushed %d subdomains for domain %q to datbase", len(finalSubs), s.Domain)
	}
}

func ConnnectDB(dsn string) *DatabaseConnection {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil {
		log.Err.Fatal(err)
	}
	return &DatabaseConnection{db}
}
