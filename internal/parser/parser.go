package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Result struct {
	Title string
	Links []string
}

func ParseHTML(html string) (Result, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return Result{}, err
	}

	result := Result{}

	// Ejemplo: obtener título de la página
	result.Title = doc.Find("title").Text()

	// Ejemplo: obtener todos los enlaces
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			result.Links = append(result.Links, href)
		}
	})

	return result, nil
}