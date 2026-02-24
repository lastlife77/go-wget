// Package downloader provides utilities for recursive page downloading.
package downloader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/lastlife77/go-wget/internal/link"
)

// Downloader manages recursive downloading of web pages.
// It controls crawl depth, concurrency, and output directory.
type Downloader struct {
	depth   int
	dir     string
	workers int
	urls    map[string]struct{}
}

// New creates a new Downloader.
//
// depth defines the maximum recursion depth.
// dir specifies the destination directory for downloaded content.
// workers sets the number of concurrent download workers.
func New(depth int, dir string, workers int) *Downloader {
	return &Downloader{
		depth:   depth,
		dir:     dir,
		workers: workers,
		urls:    make(map[string]struct{}),
	}
}

// Download recursively downloads the provided URL
// according to the Downloader configuration.
func (d *Downloader) Download(url string) error {
	l, err := link.New(url, nil)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	workersCountCh := make(chan struct{}, d.workers)
	ctx, cancel := context.WithCancel(context.Background())

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT)

	go func() {
		<-signalCh
		cancel()
		fmt.Println("Shutdowning")
	}()

	wg.Add(1)
	workersCountCh <- struct{}{}
	go d.worker(ctx, l, workersCountCh, &wg)

	wg.Wait()

	return nil
}

func (d *Downloader) worker(ctx context.Context, l *link.Link, workersCountCh chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	links := d.downloadLink(l)
	<-workersCountCh
	for _, childLink := range links {
		select {
		case <-ctx.Done():
			return
		default:
			wg.Add(1)
			workersCountCh <- struct{}{}
			go d.worker(ctx, childLink, workersCountCh, wg)
		}
	}
}

func (d *Downloader) downloadLink(l *link.Link) []*link.Link {
	fmt.Printf("Downloading %q\n", l.URL)
	if l.IsPage {
		links, err := d.downloadPage(l)
		if err != nil {
			fmt.Printf("Page %q download error: %v", l.URL, err)
		}

		return links
	}
	err := d.downloadRes(l)
	if err != nil {
		fmt.Printf("Res %q download error: %v", l.URL, err)
	}
	return []*link.Link{}
}

func (d *Downloader) downloadRes(parentLink *link.Link) error {
	resp, err := http.Get(parentLink.URL)
	if err != nil {
		return err
	}

	err = os.MkdirAll(d.dir+"/"+parentLink.GetDir(), 0777)
	if err != nil {
		return err
	}

	f, err := os.Create(d.dir + "/" + parentLink.GetPath())
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	if err != nil {
		return err
	}

	return nil
}

func (d *Downloader) downloadPage(parentLink *link.Link) ([]*link.Link, error) {
	done := make(chan struct {
		resp *http.Response
		err  error
	})

	go func() {
		resp, err := http.Get(parentLink.URL)
		done <- struct {
			resp *http.Response
			err  error
		}{
			resp: resp,
			err:  err,
		}
	}()

	var resp *http.Response
	var err error

	select {
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("Timeout err")
	case data := <-done:
		resp = data.resp
		err = data.err
	}
	if err != nil {
		return nil, err
	}

	d.urls[parentLink.URL] = struct{}{}

	if d.dir == "" {
		err = os.MkdirAll(parentLink.GetDir(), 0777)
	} else {
		err = os.MkdirAll(d.dir+"/"+parentLink.GetDir(), 0777)
	}
	if err != nil {
		return nil, err
	}

	var f *os.File
	if d.dir == "" {
		f, err = os.Create(parentLink.GetPath())
	} else {
		f, err = os.Create(d.dir + "/" + parentLink.GetPath())
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	s := bufio.NewScanner(resp.Body)

	links := []*link.Link{}

	for s.Scan() {
		str := s.Text()
		els := strings.Fields(str)
		for i := range els {
			if strings.Contains(els[i], "href") || strings.Contains(els[i], "src") {
				refData := strings.Split(els[i], `"`)
				if len(refData) < 2 {
					continue
				}

				childLink, err := link.New(refData[1], parentLink)

				if err != nil {
					fmt.Printf("Parse url %q error: %v\n", refData[1], err)
					continue
				}
				if childLink.Depth > d.depth {
					continue
				}
				refData[1] = childLink.Ref
				_, ok := d.urls[childLink.URL]
				if !ok {
					links = append(links, childLink)
				}
				els[i] = strings.Join(refData, `"`)
			}
		}
		str = strings.Join(els, " ")
		f.WriteString(str)
	}

	return links, nil
}
