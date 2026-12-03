package main

import (
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/ayuxsys/hacks/subfind/pkg/subfind"
	"github.com/ayuxsys/hacks/subfuzz/pkg/subfuzz"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"gopkg.in/ini.v1"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DatabaseConnection struct {
	*gorm.DB
}

// deferResumeState loads start index from resume file if it's not empty otherwise it returns 1
func deferResumeState() int {
	if resumeFile != "" {
		cfg, err := ini.Load(resumeFile)
		if err != nil {
			log.Err.Fatal(err)
		}
		return cfg.Section("").Key("id").MustInt(0)
	}

	return 1
}

func writeResume(idx int) {
	cfg := ini.Empty()
	cfg.Section("").Key("id").SetValue(strconv.Itoa(idx))

	if err := cfg.SaveTo("resume.cfg"); err != nil {
		log.Err.Printf("failed to write resume.cfg: %v", err)
		return
	}

	log.Info.Printf("resume.cfg saved. Next starting ID: %d", idx)
}

func scanDatabase(cfg Config) {
	log.Info.Println("scanning postgres database")

	conn := ConnnectDB(cfg.Database.URL)
	must.Panic(conn.AutoMigrate(&subfuzz.Model{}))

	log.Info.Println("fetching subfind table for total domains count")

	var totalDomainsCount int64
	if err := conn.Model(&subfind.Model{}).Count(&totalDomainsCount).Error; err != nil {
		log.Err.Fatal(err)
	}

	log.Info.Printf("found %d domains in the subfind table", int(totalDomainsCount))

	// write resume.cfg on Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// tracks the ID to resume from
	currentID := deferResumeState()

	// listen for Ctrl+C concurrently
	shutdown := make(chan struct{})
	go func() {
		<-sigChan

		log.Info.Println("Received Ctrl+C, preparing graceful shutdown...")

		writeResume(currentID)

		close(shutdown)
	}()

	for id := currentID; id <= int(totalDomainsCount); id++ {
		// Exit if Ctrl+C was received
		select {
		case <-shutdown:
			log.Info.Println("Shutdown complete")
			return
		default:
		}

		currentID = id

		log.Info.Println("fetching domain id from subfind table", id)

		// select passive subs from subfind
		var subFind subfind.Model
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

		err := conn.Save(&subfuzz.Model{
			SubFindID: subFind.ID,
			WildCard:  subFind.WildCard,
			Domain:    subFind.Domain,
			Subs:      resolvedSubs,
			Tag:       subFind.Tag,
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
