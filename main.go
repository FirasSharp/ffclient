// MIT License
//
// Copyright (c) 2025 Firas Jelassi
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package main provides the command-line interface for the ffclient application,
// which is a client for downloading multiple files from https://fuckingfast.co/
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "embed"

	"github.com/FirasSharp/ffclient/cmd"
	"github.com/SAP/jenkins-library/pkg/log"
	"github.com/spf13/cobra"
)

// Options contains the configuration options for the download client
type Options struct {
	SavePath    string // Destination directory for downloaded files
	InputFile   string // Text file containing URLs to download (one per line)
	Links       string // Comma-separated URLs to download
	Concurrency uint8
}

var opts Options

//go:embed buildinfo.json
var versionJSON []byte

type BuildInfo struct {
	Version    string    `json:"version"`
	CommitHash string    `json:"commitHash"`
	BuildTime  time.Time `json:"buildTime"`
}

var buildInfo = new(BuildInfo)

var rootCmd *cobra.Command

func init() {
	buildInfoData, err := os.ReadFile("buildinfo.json")
	if err != nil {
		log.Entry().Errorf("Error reading build info: %v\n", err)
		return
	}

	if err := json.Unmarshal(buildInfoData, &buildInfo); err != nil {
		log.Entry().Errorf("Error unmarshaling build info: %v\n", err)
		return
	}

	// rootCmd defines the main command for the ffclient application
	rootCmd = &cobra.Command{
		Use:     "ff",
		Short:   "Client for multi download from https://fuckingfast.co/",
		Long:    `Client made to download multiple files from the https://fuckingfast.co/ hosting service.`,
		Version: fmt.Sprintf("%s\ncommit: %s\nbuilt: %s", buildInfo.Version, buildInfo.CommitHash, buildInfo.BuildTime),
		Run: func(_ *cobra.Command, _ []string) {
			if err := cmd.ExecuteMultiDownload(opts.SavePath, opts.InputFile, opts.Links, opts.Concurrency); err != nil {
				log.Entry().WithError(err).Fatal()
			}
			log.Entry().Info("Successfully executed!")
		},
	}
}

// main is the entry point for the application
func main() {
	currentPath, err := getCurrentPath()
	if err != nil {
		log.Entry().Errorf("Error getting download path: %v\n", err)
		return
	}

	rootCmd.Flags().StringVarP(&opts.SavePath, "savePath", "s", currentPath, "Destination directory for downloaded files.")
	rootCmd.Flags().StringVarP(&opts.InputFile, "inputFile", "i", "", "Text file containing URLs to download (one fuckingfast.co URL per line)")
	rootCmd.Flags().StringVarP(&opts.Links, "links", "l", "", "Comma-separated fuckingfast.co URLs (e.g., \"https://fuckingfast.co/file1,https://fuckingfast.co/file2\")")
	rootCmd.Flags().Uint8VarP(&opts.Concurrency, "concurrency", "c", 0, "Max number of simultaneous downloads, e.g. -c 4 downloads 4 files at a time (0 = no limit, download all at once)")
	rootCmd.MarkFlagsMutuallyExclusive("inputFile", "links")
	rootCmd.MarkFlagsOneRequired("inputFile", "links")

	fmt.Println(`
/*
* ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
* ~     ___  ___   __  __    __  ___  _  _  ____     ~
* ~    (  _)(  _) / _)(  )  (  )(  _)( \( )(_  _)    ~
* ~     ) _) ) _)( (_  )(__  )(  ) _) )  (   )(      ~
* ~    (_)  (_)   \__)(____)(__)(___)(_)\_) (__)     ~
* ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
*/`)

	if err := rootCmd.Execute(); err != nil {
		log.Entry().Error(err)
		os.Exit(1)
	}
}

// getCurrentPath returns current path
// Returns an error if the home directory cannot be determined.
func getCurrentPath() (string, error) {
	ex, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Dir(ex), nil
}
