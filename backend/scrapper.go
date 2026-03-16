package backend

import (
	"github.com/gocolly/colly"
	"log"
	"net/http"
)

func ScrapData(w http.ResponseWriter, r *http.Request) {
	log.Println("start scrapper")
	c := colly.NewCollector(
		colly.AllowedDomains("https://replit.com/"),
	)
	log.Println("hi", c)
	//Find and search and print the product name.
	c.OnHTML("body > center:nth-child(1) > a", func(e *colly.HTMLElement) {
		links := e.ChildAttr("a", "href")
		log.Println("Product Name:", e, links)

	})

	//c.OnRequest()
	c.Visit("https://635eba89-d2ee-432b-a584-af601d816791-00-2f7ga1jyfm6c3.sisko.repl.co")
}
