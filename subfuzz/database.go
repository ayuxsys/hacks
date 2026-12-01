package main

import (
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

func scanDatabase(cfg Config) {
	log.Info.Println("scanning postgres database")

	conn := ConnnectDB(cfg.Database.URL)
	must.Panic(conn.AutoMigrate(&sfModel.SubFuzz{}))

	log.Info.Println("fetching subfind table for total domains count")

	var totalDomainsCount int64
	if err := conn.Model(&model.SubFind{}).Count(&totalDomainsCount).Error; err != nil {
		log.Err.Fatal(err)
	}

	log.Info.Printf("found %d domains in the subfind table", int(totalDomainsCount))

	for id := 1; id <= int(totalDomainsCount); id++ {
		log.Info.Println("fetching domain id from subfind table", id)

		// select passive subs from subfind
		var subFind model.SubFind
		if err := conn.Select("*").Where("id=(?)", id).First(&subFind).Error; err != nil {
			log.Err.Printf("error fetching domain. id=%d: %v", id, err)
			continue
		}
		log.Info.Printf("scanning domain %q subs=%d", subFind.Domain, len(subFind.Subs))

		// create list of permutated hosts to resolve
		var permsHosts []string
		if cfg.App.Alterx {
			permsHosts = append(permsHosts, runAlterx(subFind.Subs)...)
		}
		if cfg.App.Resub {
			permsHosts = append(permsHosts, runResub(subFind.Domain)...)
		}

		// create a temporary file for saving pureDNS output (todo: useless capture stdout instead)
		pureDNSOut, cleanup := file.TempFilePath()
		defer cleanup()

		// resolve permutated hosts using puredns
		if err := runPureDNS(permsHosts, pureDNSOut); err != nil {
			log.Err.Printf("'runPureDNS': %v", err)
			continue
		}

		resolvedSubs := file.MustPathToSlice(pureDNSOut)
		log.Info.Printf("fuzzed_subs=%d, domain=%q", len(resolvedSubs), subFind.Domain)

		if len(resolvedSubs) == 0 {
			log.Warn.Println("no subdomains found :(")
		}

		err := conn.Save(&sfModel.SubFuzz{
			Domain: subFind.Domain,
			Subs:   strings.Join(resolvedSubs, "\n"),
			Tag:    subFind.Tag,
		}).Error

		if err != nil {
			log.Err.Printf("error save domain=%s: %v", subFind.Domain, err)
			continue
		}

		log.OK.Printf("saved domain=%q, subs=%d to table subfuzz", subFind.Domain, len(resolvedSubs))
	}
}

func ConnnectDB(dsn string) *DatabaseConnection {
	var mode logger.LogLevel
	switch {
	case silent:
		mode = logger.Silent
	default:
		mode = logger.Warn
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(mode)})
	if err != nil {
		log.Err.Fatal(err)
	}
	return &DatabaseConnection{db}
}
