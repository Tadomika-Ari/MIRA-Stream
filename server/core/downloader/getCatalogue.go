// check github downloader for example
package downloader

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var catalogueAnchorPattern = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a\s*>`)
var catalogueHrefPattern = regexp.MustCompile(`(?is)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
var catalogueTagPattern = regexp.MustCompile(`(?s)<[^>]*>`)
var catalogueSlugPattern = regexp.MustCompile(`^/catalogue/([^/]+)/?$`)

var catalogueLabels = map[string]struct{}{
	"Anime": {}, "Scans": {}, "Webcomic": {}, "Film": {}, "Autres": {},
	"VOSTFR": {}, "VF": {}, "VASTFR": {}, "VCN": {},
}

func GetCatalogue(search string, nb int) ([]string, error) {
	links := make([]string, 0)
	seen := make(map[string]struct{})
	jar, err := cookiejar.New(nil)
	if err != nil {
		return links, err
	}
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	catalogueURL, err := url.Parse("https://anime-sama.tv/catalogue/")
	if err != nil {
		return links, err
	}
	for page := 1; page < 500; page++ {
		pageURL := *catalogueURL
		query := pageURL.Query()
		query.Set("page", strconv.Itoa(page))
		if search != "" {
			query.Set("search", search)
		}
		pageURL.RawQuery = query.Encode()
		req, err := http.NewRequest(http.MethodGet, pageURL.String(), nil)
		if err != nil {
			return links, fmt.Errorf("create catalogue request: %w", err)
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:130.0) Gecko/20100101 Firefox/130.0")
		resp, err := client.Do(req)
		if err != nil {
			return links, fmt.Errorf("request catalogue page %d: %w", page, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return links, fmt.Errorf("read catalogue page %d: %w", page, readErr)
		}
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return links, fmt.Errorf("catalogue page %d returned HTTP %s: %s", page, resp.Status, strings.TrimSpace(string(body)))
		}
		newCount := 0
		for _, match := range catalogueAnchorPattern.FindAllStringSubmatch(string(body), -1) {
			hrefMatch := catalogueHrefPattern.FindStringSubmatch(match[1])
			if len(hrefMatch) == 0 {
				continue
			}
			href := firstNonEmpty(hrefMatch[1], hrefMatch[2], hrefMatch[3])
			parsedHref, err := url.Parse(html.UnescapeString(href))
			if err != nil {
				continue
			}
			absoluteURL := catalogueURL.ResolveReference(parsedHref)
			slugMatch := catalogueSlugPattern.FindStringSubmatch(absoluteURL.Path)
			if len(slugMatch) < 2 || !hasCatalogueLabel(match[2]) {
				continue
			}
			slug := slugMatch[1]
			if _, exists := seen[slug]; exists {
				continue
			}
			seen[slug] = struct{}{}
			link := absoluteURL.String()
			links = append(links, link)
			newCount++
		}
		if newCount == 0 {
			break
		}
		if page < 499 {
			time.Sleep(time.Second)
		}
	}
	if nb == -1 {
		fmt.Println(links)
		return links, nil
	} else {
		if nb < 0 || nb >= len(links) {
			fmt.Printf("index %d out of range (catalogue has %d entries)\n", nb, len(links))
			return links, nil
		}
		fmt.Println(links[nb])
		return links, nil
	}
}

func hasCatalogueLabel(anchorHTML string) bool {
	text := html.UnescapeString(catalogueTagPattern.ReplaceAllString(anchorHTML, " "))
	for _, token := range strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '/' || r == '|' || r == ' ' || r == '\n' || r == '\t' || r == '\r'
	}) {
		if _, ok := catalogueLabels[token]; ok {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
