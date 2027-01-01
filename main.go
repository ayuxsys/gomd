package main

import (
	"net/http"
	"os"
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
	skipDirs       = ".git"
	assetsExt      = "png,svg,jpg,jpeg,webp,gif,ico,avif,bmp,tiff,apng,mp4,webm,mp3,wav,ogg,woff,woff2,ttf,otf,eot,json,xml,txt,pdf"
	requestTimeout = 10
	useGithub      = false
	basePath       string
)

func init() {
	printBanner()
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
	pflag.BoolVar(&useGithub, "github", useGithub, "explictly use github api as markdown parser (otherwise used as fallback when marked fails)")
	pflag.StringVarP(&basePath, "base-path", "b", "/", "set the base path under which the website is served (useful when hosting under a subpath, e.g. GitHub Pages)")
	showVersionAndExit := pflag.BoolP("version", "v", false, "print current gomd version and exit")

	pflag.Parse()

	if *showVersionAndExit {
		log.Info.Printf("current gomd version %q", VersionString())
		os.Exit(0)
	}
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

	if targetFolder == "" {
		log.Info.Println("Run with -h or --help to see available options.")
	}
}
