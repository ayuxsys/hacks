package log

import (
	"log"
	"os"

	"github.com/fatih/color"
)

var (
	Info  = log.New(os.Stderr, color.CyanString("[info] "), 0)
	Error = log.New(os.Stderr, color.RedString("[error] "), log.Lshortfile)
	Warn  = log.New(os.Stderr, color.YellowString("[warn] "), log.Lshortfile)
	Debug = log.New(os.Stderr, color.MagentaString("[debug] "), log.Lshortfile)
)
