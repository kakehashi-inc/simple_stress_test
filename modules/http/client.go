package http

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

func ProcessURL(url string, client *http.Client, logf func(string, ...interface{}), traceLogger interface{ Printf(string, ...interface{}) }, cacheDir string) error {
	resp, err := client.Get(url)
	if err != nil {
		logf("Error fetching %s: %v\n", url, err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		logf("Error status %d for %s\n", resp.StatusCode, url)
		return nil
	}

	logf("Successfully fetched %s\n", url)

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		logf("Error reading response for %s: %v\n", url, err)
		return nil
	}

	if isHTML(resp.Header.Get("Content-Type")) {
		linkedResources := extractResources(content, url)
		traceLogger.Printf("Found %d resources in %s\n", len(linkedResources), url)
		for _, resource := range linkedResources {
			if err := processResource(resource, client, logf, traceLogger, cacheDir); err != nil {
				return err
			}
		}
	}

	return nil
}

func isHTML(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "text/html")
}

func extractResources(content []byte, baseURL string) []string {
	doc, err := html.Parse(strings.NewReader(string(content)))
	if err != nil {
		return nil
	}

	var resources []string
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.ElementNode {
			var attr string
			switch n.Data {
			case "img", "script":
				attr = "src"
			case "link":
				for _, a := range n.Attr {
					if a.Key == "rel" && strings.ToLower(a.Val) == "stylesheet" {
						attr = "href"
						break
					}
				}
			}
			if attr != "" {
				for _, a := range n.Attr {
					if a.Key == attr {
						if absURL, err := resolveURL(baseURL, a.Val); err == nil {
							resources = append(resources, absURL)
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(doc)
	return resources
}

func resolveURL(base, ref string) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	refURL, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return baseURL.ResolveReference(refURL).String(), nil
}

func processResource(resourceURL string, client *http.Client, logf func(string, ...interface{}), traceLogger interface{ Printf(string, ...interface{}) }, cacheDir string) error {
	domain, path, err := urlToFilename(resourceURL, resourceURL)
	if err != nil {
		traceLogger.Printf("Error processing URL %s: %v\n", resourceURL, err)
		return nil
	}

	domainDir := filepath.Join(cacheDir, domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return fmt.Errorf("failed to create domain directory for %s: %v", domain, err)
	}

	filename := filepath.Join(domainDir, path)

	// キャッシュが存在する場合はスキップ
	if _, err := os.Stat(filename); err == nil {
		return nil
	}

	resp, err := client.Get(resourceURL)
	if err != nil {
		logf("Error fetching resource %s: %v\n", resourceURL, err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		logf("Error status %d for resource %s\n", resp.StatusCode, resourceURL)
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("failed to create directories for %s: %v", filename, err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create cache file for resource %s: %v", resourceURL, err)
	}
	defer file.Close()

	if _, err = io.Copy(file, resp.Body); err != nil {
		return fmt.Errorf("failed to save resource %s: %v", resourceURL, err)
	}

	traceLogger.Printf("successfully downloaded and cached resource: %s\n", resourceURL)
	return nil
}

func urlToFilename(resourceURL string, baseURL string) (string, string, error) {
	parsedURL, err := url.Parse(resourceURL)
	if err != nil {
		return "", "", fmt.Errorf("error parsing URL %s: %v", resourceURL, err)
	}

	if !parsedURL.IsAbs() {
		baseURLParsed, err := url.Parse(baseURL)
		if err != nil {
			return "", "", fmt.Errorf("error parsing base URL %s: %v", baseURL, err)
		}
		parsedURL = baseURLParsed.ResolveReference(parsedURL)
	}

	domain := parsedURL.Hostname()

	path := parsedURL.Path
	if path == "" || path == "/" {
		path = "/index.html"
	}

	if parsedURL.RawQuery != "" {
		path += "_" + url.QueryEscape(parsedURL.RawQuery)
	}

	path = strings.TrimPrefix(path, "/")
	path = strings.ReplaceAll(path, "/", "_")

	if len(path) > 200 {
		ext := filepath.Ext(path)
		path = path[:196] + ext
	}

	return domain, path, nil
}
