package link

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		url     string
		parent  *Link
		exp     *Link
		getDir  string
		getPath string
	}{
		// 0
		{
			url:    "https://nginx.org/ru/docs/beginners_guide.html",
			parent: nil,
			exp: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			getDir:  "nginx.org/ru/docs",
			getPath: "nginx.org/ru/docs/beginners_guide.html",
		},
		// 1
		{
			url: "../../css/style_ru.css",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org/css/style_ru.css",
				Ref:    "../../css/style_ru.css",
				dir:    []string{"nginx.org", "css"},
				name:   "style_ru.css",
				anchor: "",
				IsPage: false,
				Depth:  1,
			},
			getDir:  "nginx.org/css",
			getPath: "nginx.org/css/style_ru.css",
		},
		// 2
		{
			url: "https://github.com/kubernetes/ingress-nginx",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://github.com/kubernetes/ingress-nginx",
				Ref:    "../../../github.com/kubernetes/ingress-nginx.html",
				dir:    []string{"github.com", "kubernetes"},
				name:   "ingress-nginx.html",
				anchor: "",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "github.com/kubernetes",
			getPath: "github.com/kubernetes/ingress-nginx.html",
		},
		// 3
		{
			url: "https://github.com/kubernetes/ingress-nginx#title",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://github.com/kubernetes/ingress-nginx",
				Ref:    "../../../github.com/kubernetes/ingress-nginx.html#title",
				dir:    []string{"github.com", "kubernetes"},
				name:   "ingress-nginx.html",
				anchor: "title",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "github.com/kubernetes",
			getPath: "github.com/kubernetes/ingress-nginx.html",
		},
		// 4
		{
			url: "install.html",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org/ru/docs/install.html",
				Ref:    "install.html",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "install.html",
				anchor: "",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "nginx.org/ru/docs",
			getPath: "nginx.org/ru/docs/install.html",
		},
		// 5
		{
			url: "#title",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "#title",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "title",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "nginx.org/ru/docs",
			getPath: "nginx.org/ru/docs/beginners_guide.html",
		},
		// 6
		{
			url: "../../en/books.html#title",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org/en/books.html",
				Ref:    "../../en/books.html#title",
				dir:    []string{"nginx.org", "en"},
				name:   "books.html",
				anchor: "title",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "nginx.org/en",
			getPath: "nginx.org/en/books.html",
		},
		// 7
		{
			url: "/img/nginx_logo.svg",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org/ru/docs/img/nginx_logo.svg",
				Ref:    "/img/nginx_logo.svg",
				dir:    []string{"nginx.org", "ru", "docs", "img"},
				name:   "nginx_logo.svg",
				anchor: "",
				IsPage: false,
				Depth:  1,
			},
			getDir:  "nginx.org/ru/docs/img",
			getPath: "nginx.org/ru/docs/img/nginx_logo.svg",
		},
		// 8
		{
			url: "/",
			parent: &Link{
				URL:    "https://nginx.org/ru/docs/beginners_guide.html",
				Ref:    "",
				dir:    []string{"nginx.org", "ru", "docs"},
				name:   "beginners_guide.html",
				anchor: "",
				IsPage: true,
				Depth:  0,
			},
			exp: &Link{
				URL:    "https://nginx.org",
				Ref:    "../../index.html",
				dir:    []string{"nginx.org"},
				name:   "index.html",
				anchor: "",
				IsPage: true,
				Depth:  1,
			},
			getDir:  "nginx.org",
			getPath: "nginx.org/index.html",
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v", i), func(t *testing.T) {
			act, err := New(test.url, test.parent)
			if err != nil {
				t.Fatalf("Unexpected err: %v", err)
			}
			if !reflect.DeepEqual(act, test.exp) {
				t.Fatalf("Link:\nActual:\n%v\nExpected:\n%v\n", act, test.exp)
			}
			if test.getDir != act.GetDir() {
				t.Fatalf("GetDir:\nActual:\n%v\nExpected:\n%v\n", act.GetDir(), test.getDir)
			}
			if test.getPath != act.GetPath() {
				t.Fatalf("GetPath:\nActual:\n%v\nExpected:\n%v\n", act.GetDir(), test.getDir)
			}
		})
	}
}

func TestNewDir(t *testing.T) {
	tests := []struct {
		url string
		dir []string
	}{
		{
			"https://nginx.org/ru/docs/beginners_guide.html",
			[]string{"nginx.org", "ru", "docs"},
		},
		{
			"https://nginx.org/ru/docs/",
			[]string{"nginx.org", "ru", "docs"},
		},
		{
			"https://nginx.org/",
			[]string{"nginx.org"},
		},
		{
			"https://nginx.org",
			[]string{"nginx.org"},
		},
		{
			"https://nginx.org/docs.",
			[]string{"nginx.org"},
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v", i), func(t *testing.T) {
			u, err := url.Parse(test.url)
			if err != nil {
				t.Fatalf("Url parse error %v\n", err)
			}
			act := newDir(u)
			if !slices.Equal(act, test.dir) {
				t.Fatalf("Actual %q\n\rExpected %q", act, test.dir)
			}
		})
	}
}

func TestNewName(t *testing.T) {
	tests := []struct {
		url    string
		name   string
		isPage bool
	}{
		{
			"https://nginx.org/ru/docs/beginners_guide.html",
			"beginners_guide.html",
			true,
		},
		{
			"https://nginx.org/ru/docs/",
			"index.html",
			true,
		},
		{
			"https://nginx.org/",
			"index.html",
			true,
		},
		{
			"https://nginx.org",
			"index.html",
			true,
		},
		{
			"https://nginx.org/docs.css",
			"docs.css",
			false,
		},
		{
			"https://nginx.org/docs",
			"docs.html",
			true,
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v", i), func(t *testing.T) {
			u, err := url.Parse(test.url)
			if err != nil {
				t.Fatalf("Url parse error %v\n", err)
			}
			name, isPage := newName(u)
			if name != test.name {
				t.Fatalf("Actual %q\n\rExpected %q", name, test.name)
			}
			if isPage != test.isPage {
				t.Fatalf("Actual %v\n\rExpected %v", isPage, test.isPage)
			}
		})
	}
}

func TestJoinURL(t *testing.T) {
	tests := []struct {
		parentURL string
		childURL  string
		exp       string
	}{
		{
			"https://nginx.org/ru/docs/beginners_guide.html",
			"../../css/style_ru.css",
			"https://nginx.org/css/style_ru.css",
		},
		{
			"https://nginx.org/ru/docs/beginners_guide.html",
			"../../en/books.html#title",
			"https://nginx.org/en/books.html#title",
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v", i), func(t *testing.T) {
			act, err := joinURL(test.parentURL, test.childURL)
			if err != nil {
				t.Fatalf("Error: %v", err)
			}
			if act != test.exp {
				t.Fatalf("Actual %q\n\rExpected %q", act, test.exp)
			}
		})
	}
}
