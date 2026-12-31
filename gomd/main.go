package main

import (
	"net/http"
	"time"

	"github.com/ayuxsys/pkg/log"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
)

var (
	targetFolder   string
	outputFolder   = "gomd-output"
	serve          = false
	port           = "8000"
	skipDirs       = ".git,npm"
	assetsExt      = "png,svg,jpg,jpeg,webp,gif,ico,avif,bmp,tiff,apng,mp4,webm,mp3,wav,ogg,woff,woff2,ttf,otf,eot,json,xml,txt,pdf"
	requestTimeout = 10
	useMarked      = false
)

func init() {
	parseFlags()

	http.DefaultClient.Timeout = time.Duration(requestTimeout) * time.Minute
	godotenv.Load()
}

func parseFlags() {
	pflag.StringVarP(&targetFolder, "target", "t", targetFolder, "target folder containing markdown files")
	pflag.StringVarP(&outputFolder, "output", "o", outputFolder, "path to the output folder to write html files into or serve webserver")
	pflag.BoolVarP(&serve, "serve", "s", serve, "start a webserver on the provided port to serve the converted html files")
	pflag.StringVarP(&port, "port", "p", port, "target port to start the webserver on")
	pflag.StringVar(&skipDirs, "skip", skipDirs, "comma seperated list to directories to skip")
	pflag.StringVar(&assetsExt, "assets-ext", assetsExt, "comma seperated file extension to allow in assets")
	pflag.BoolVar(&useMarked, "marked", useMarked, "explictly use marked as markdown parser (otherwise used as fallback when github API fails)")

	pflag.Parse()
}

func main() {
	if targetFolder != "" {
		if err := walkAndProcess(targetFolder); err != nil {
			panic(err)
		}
	}

	if serve {
		log.Info.Println("serving folder", outputFolder)
		fs := http.FileServer(http.Dir(outputFolder))
		http.Handle("/", middleware.Logger(fs))
		log.Info.Println("server running at http://localhost:" + port)
		log.Err.Fatal(http.ListenAndServe(":"+port, nil))
	}
}
