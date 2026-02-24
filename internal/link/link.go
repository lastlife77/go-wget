// Package link provides utilities for working with links
// used during recursive downloading.
package link

import (
	"fmt"
	neturl "net/url"
	"strings"
)

// Link represents a parsed link discovered during crawling.
// It contains information required for downloading and
// generating local file paths.
type Link struct {
	// URL is the original absolute URL.
	URL string

	// Ref is the local reference used inside downloaded pages.
	Ref string

	dir    []string
	name   string
	anchor string

	// IsPage reports whether the link points to an HTML page.
	// If false, it represents a static resource (CSS, JS, images, etc.).
	IsPage bool

	// Depth indicates recursion depth of this link.
	Depth int
}

// GetPath returns the full file path for saving this link.
func (l *Link) GetPath() string {
	if len(l.dir) == 0 {
		return l.name
	}

	return strings.Join(l.dir, "/") + "/" + l.name
}

// GetDir returns the directory path where this link should be stored.
func (l *Link) GetDir() string {
	return strings.Join(l.dir, "/")
}

// New parses the given URL and creates a child Link
// based on the provided parent link.
func New(url string, parent *Link) (*Link, error) {
	u, err := neturl.Parse(url)
	if err != nil {
		return nil, err
	}
	if url == "/" {
		return newMain(u, parent)
	}

	if u.IsAbs() {
		return newAbs(url, u, parent)
	}

	return newRel(url, u, parent)
}

func newMain(u *neturl.URL, parent *Link) (*Link, error) {
	link := &Link{}

	u, err := neturl.Parse(parent.URL)
	if err != nil {
		return nil, err
	}
	u.Path = ""

	link.URL = u.String()

	link.dir = newDir(u)
	link.name, link.IsPage = newName(u)

	for i := 1; i < len(parent.dir); i++ {
		link.Ref += "../"
	}
	link.Ref += "index.html"
	link.Depth = parent.Depth + 1

	return link, nil
}

func newRel(url string, u *neturl.URL, parent *Link) (*Link, error) {
	if parent == nil {
		return nil, fmt.Errorf("The base url must be absolute: %q", url)
	}
	link := &Link{}

	// anchor url
	if len(u.Path) == 0 {
		link.URL = parent.URL
		link.dir = parent.dir
		link.name = parent.name
		link.IsPage = true
		link.anchor = u.Fragment
		link.Ref = url
		link.Depth++

		return link, nil
	}

	link.Ref = url

	var err error
	link.URL, err = joinURL(parent.URL, url)
	if err != nil {
		return nil, fmt.Errorf("Join url error: %q, %q", parent.URL, url)
	}
	u, err = neturl.Parse(link.URL)
	if err != nil {
		return nil, err
	}
	if len(u.Fragment) != 0 {
		link.URL = removeAnchorFromURL(link.URL)
	}

	link.dir = newDir(u)
	link.name, link.IsPage = newName(u)
	link.anchor = u.Fragment
	link.Depth = parent.Depth + 1

	return link, nil
}

func newAbs(url string, u *neturl.URL, parent *Link) (*Link, error) {
	link := &Link{}

	link.URL = url
	if len(u.Fragment) != 0 {
		link.URL = removeAnchorFromURL(link.URL)
	}
	link.dir = newDir(u)
	link.name, link.IsPage = newName(u)
	link.anchor = u.Fragment

	if parent == nil {
		link.Depth = 0
		link.Ref = ""
	} else {
		link.Ref = newAbsRef(link, parent.dir)
		link.Depth = parent.Depth + 1
	}

	return link, nil
}

func newDir(u *neturl.URL) []string {
	dir := []string{}
	dir = append(dir, u.Hostname())

	if len(u.Path) == 0 {
		return dir
	}

	path := strings.Split(u.Path[1:], "/")
	for i := 0; i < len(path)-1; i++ {
		dir = append(dir, path[i])
	}

	return dir
}

// return name and isPage
func newName(u *neturl.URL) (string, bool) {
	if len(u.Path) == 0 {
		return "index.html", true
	}
	if u.Path[len(u.Path)-1] == '/' {
		return "index.html", true
	}

	idx := strings.LastIndex(u.Path, "/")
	if idx == -1 {
		return "index.html", true
	}
	name := u.Path[idx+1:]

	idx = strings.Index(name, ".")
	if idx == -1 {
		return name + ".html", true
	}
	if name[idx:] != ".html" {
		return name, false
	}

	return name, true
}

func joinURL(parentURL string, childURL string) (string, error) {
	url, err := neturl.JoinPath(parentURL, "../"+childURL)
	if err != nil {
		return url, err
	}

	url = strings.Replace(url, "%23", "#", 1)

	return url, nil
}

func newAbsRef(link *Link, parentDir []string) string {
	ref := ""

	for i := 0; i < len(parentDir); i++ {
		ref += "../"
	}

	ref += link.GetPath()
	if len(link.anchor) != 0 {
		ref += "#" + link.anchor
	}

	return ref
}

func removeAnchorFromURL(url string) string {
	idx := strings.LastIndex(url, "#")
	if idx != -1 {
		return url[:idx]
	}

	return url
}
