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

// Package pkg contains the ffclient and helper methods.
package pkg

import (
	"errors"
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"

	"github.com/PuerkitoBio/goquery"
	"github.com/SAP/jenkins-library/pkg/log"
	"github.com/vbauerster/mpb/v8"
	_ "github.com/vbauerster/mpb/v8/decor"
)

var jar, _ = cookiejar.New(nil)
var client *http.Client = &http.Client{
	Jar: jar,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	},
	Timeout: 30 * time.Second,
}

// FFDownloader represents a downloader for resources from https://fuckingfast.co/
// It handles URL validation, content fetching, and file downloading.
type FFDownloader struct {
	pageUrl     string
	downloadUrl string
	isValid     bool
	fileName    string
	fileSize    int64
	done        bool
	path        string
}

// NewFF creates a new FFDownloader instance and validates the provided page URL.
// It takes a page URL string and a progress bar spinner as parameters.
// Returns a new FFDownloader instance and an error if validation fails.
func NewFF(pageUrl, path string, spinner *mpb.Bar) (*FFDownloader, error) {
	ff := new(FFDownloader)
	ff.pageUrl = pageUrl
	ff.path = path
	return ff, ff.validateAndPrepareDownload(spinner)
}

// PageUrl returns the page URL associated with the FFDownloader.
func (ff *FFDownloader) PageUrl() string {
	return ff.pageUrl
}

// IsValid returns whether the FFDownloader has a valid configuration.
func (ff *FFDownloader) IsValid() bool {
	return ff.isValid
}

// DownloadUrl returns the download URL extracted from the page.
func (ff *FFDownloader) DownloadUrl() string {
	return ff.downloadUrl
}

// FileName returns the filename extracted from the page content.
func (ff *FFDownloader) FileName() string {
	return ff.fileName
}

// FileSize returns the total size in bytes of the file.
func (ff *FFDownloader) FileSize() int64 {
	return ff.fileSize
}

// Done return true if the file is already downloaded, used to avoid re downloading in case of crash
func (ff *FFDownloader) Done() bool {
	return ff.done
}

// FullPath return the file path incl. file
func (ff *FFDownloader) FullPath() string {
	return filepath.Join(ff.path, ff.FileName())
}

// validateAndPrepareDownload validates the source URL, fetches page content,
// extracts download URL and filename. It takes a progress bar spinner as parameter.
// Returns an error if any step in the validation process fails.
func (ff *FFDownloader) validateAndPrepareDownload(spinner *mpb.Bar) error {
	defer spinner.Increment()

	sourcePath, ok := ff.validateAndGetSourcePath()
	if !ok {
		return errors.New("Invalid Url!")
	}

	err := ff.extractDownloadURL(sourcePath)
	if err != nil {
		return err
	}

	err = ff.setFileSizeAndFileSize()
	if err != nil {
		return err
	}

	err = ff.setDone()
	if err != nil {
		return err
	}

	ff.isValid = true
	return nil
}

// Download performs the actual file download to the specified path.
// It takes a destination path and a progress bar as parameters.
// Returns an error if the download fails at any stage.
func (ff *FFDownloader) Download(path string, bar *mpb.Bar) error {
	t := &http.Transport{
		Proxy:     http.ProxyFromEnvironment,
		Protocols: new(http.Protocols),
	}
	t.Protocols.SetHTTP1(true) // using http 1.1 so concurrent requests use each their own connection and improve download speed
	c := &http.Client{Transport: t}

	req, err := http.NewRequest(http.MethodGet, ff.DownloadUrl(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36")

	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download for %s failed with status: %v", ff.FileName(), resp.StatusCode)
	}

	destName := ff.FullPath()
	dest, err := os.Create(destName)
	if err != nil {
		return err
	}
	defer dest.Close()

	reader, err := bar.ProxyReader(resp.Body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	defer func() {
		_ = reader.Close()
	}()

	_, err = io.Copy(dest, reader)
	if err != nil {
		return err
	}

	return nil
}

// validateAndGetSourcePath checks if the page URL belongs to the expected domain.
// Returns true if the URL is valid, false otherwise and the url path
func (ff *FFDownloader) validateAndGetSourcePath() (string, bool) {
	link, err := url.ParseRequestURI(ff.pageUrl)
	if err != nil {
		return "", false
	}
	ffdomain, _ := url.ParseRequestURI("https://fuckingfast.co/")
	sourcePath := strings.Split(link.Path, "#")[0]
	return sourcePath, (link.Host == ffdomain.Host) && (link.Scheme == ffdomain.Scheme)
}

// extractDownloadURL searches the page content for the download URL.
// It takes the page content as a byte slice and returns the found URL or an error.
func (ff *FFDownloader) extractDownloadURL(sourcePath string) error {
	pageUrl := "https://fuckingfast.co/f%s/go"
	pageUrl = fmt.Sprintf(pageUrl, sourcePath)
	req, err := http.NewRequest("POST", pageUrl, nil)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.7")
	req.Header.Set("Content-Length", "0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://fuckingfast.co")
	req.Header.Set("Referer", pageUrl)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		log.Entry().Warnf("Issue with fetching %s, status code %v", pageUrl, resp.StatusCode)
		return fmt.Errorf("Issue with fetching %s, status code %v", pageUrl, resp.StatusCode)
	}

	ff.downloadUrl = resp.Header.Get("Hx-Redirect")

	return nil
}

// setFileName retrieves the content of the page URL.
// Returns the title or an error.
func (ff *FFDownloader) setFileName() error {

	req, err := http.NewRequest("GET", ff.pageUrl, nil)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.7")
	req.Header.Set("Content-Length", "0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://fuckingfast.co")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	defer resp.Body.Close()
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 {
		log.Entry().Warnf("Issue with fetching %s , status code %v", ff.pageUrl, resp.StatusCode)
		return fmt.Errorf("Issue with fetching %s , status code %v", ff.pageUrl, resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return err
	}

	title := strings.TrimSpace(doc.Find("span.text-xl").First().Text())
	ff.fileName = title
	return nil
}

// setFileSizeAndFileSize retrieves the size and file name via HTTP GET request.
// Takes a URL and set the file size in bytes and the filename, returns an error if the request fails.
func (ff *FFDownloader) setFileSizeAndFileSize() error {
	resp, err := client.Get(ff.DownloadUrl())
	if err != nil {
		return err
	}

	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned: %s", resp.Status)
	}

	if resp.ContentLength == 0 {
		return fmt.Errorf("Content-Length not provided")
	}

	if len(resp.Header["Content-Disposition"]) == 0 {
		return fmt.Errorf("Content-Disposition not provided")
	}

	ff.fileSize = resp.ContentLength
	ff.fileName, err = ff.parseFileName(resp.Header["Content-Disposition"][0])
	return nil
}

func (ff *FFDownloader) parseFileName(contentDisposition string) (string, error) {
	_, filename, err := mime.ParseMediaType(contentDisposition)
	if err != nil {
		return "", err
	}
	return filename["filename"], nil
}

func (ff *FFDownloader) setDone() error {
	fs, err := os.Stat(ff.FullPath())
	
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	ff.done = fs.Size() == ff.FileSize()
	return nil
}
