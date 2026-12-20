package main

import (
	"cmp"
	"flag"
	"fmt"
	"runtime/debug"
	"slices"

	"github.com/raulviigipuu/dupl/internal/finder"
	"github.com/raulviigipuu/dupl/internal/logx"
)

// Version can be overridden at build time via -ldflags.
var Version string

func buildVersion() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	logx.Init(nil)

	// Define command-line flags
	rootPath := flag.String("path", ".", "Specify root directory (default: current dir)")
	pathAlias := flag.String("p", "", "Alias for -path")
	help := flag.Bool("help", false, "Show help")
	helpAlias := flag.Bool("h", false, "Show help (short)")
	versionFlag := flag.Bool("v", false, "Show version and exit")

	flag.Parse()

	if *help || *helpAlias {
		printHelp()
		return
	}

	if *versionFlag {
		fmt.Printf("dupl version: %s\n", buildVersion())
		return
	}

	// Support -p alias or positional argument as path
	if *pathAlias != "" {
		*rootPath = *pathAlias
	} else if args := flag.Args(); len(args) > 0 {
		*rootPath = args[0]
	}

	logx.Info(fmt.Sprintf("Searching for duplicate files in: %s", *rootPath))

	duplicates, err := finder.Find(*rootPath)
	if err != nil {
		logx.FatalErr(err)
	}

	// Collect and sort duplicate groups for deterministic output.
	var keys []finder.FileData
	for key, files := range duplicates {
		if len(files) > 1 {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b finder.FileData) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.Size, b.Size)
	})

	if len(keys) == 0 {
		logx.Info("No duplicate files found.")
		return
	}

	for _, key := range keys {
		files := duplicates[key]
		logx.Info(fmt.Sprintf("Duplicates found (%s, %d bytes):", key.Name, key.Size))
		for _, file := range files {
			logx.Info("  " + file)
		}
	}
	logx.Info(fmt.Sprintf("Found %d duplicate group(s).", len(keys)))
}

func printHelp() {
	fmt.Println("dupl — Fast duplicate file finder")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  dupl [options] [path]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -path string     Root directory to scan (default: \".\")")
	fmt.Println("  -p string        Alias for -path")
	fmt.Println("  -v               Show version and exit")
	fmt.Println("  -h, -help        Show this help and exit")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  dupl -p /data/photos")
	fmt.Println("  dupl -path ./backup")
	fmt.Println("  dupl ./backup")
	fmt.Println("  dupl -v")
}
