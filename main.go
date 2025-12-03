package main

import (
	"fmt"
	"strings"

	"github.com/gocolly/colly"
)

type Stock struct {
	Symbol  string
	LTP     string
	Change  string
	Percent string
	High    string
	Low     string
	Volume  string
}

func main() {
	c := colly.NewCollector()
	var stocks []Stock

	c.OnHTML("#ctl00_ContentPlaceHolder1_LiveTrading tr", func(h *colly.HTMLElement) {
		cols := h.DOM.Find("td")
		if cols.Length() == 0 {
			return
		}
		text := func(i int) string {
			return strings.TrimSpace(cols.Eq(i).Text())
		}
		stock := Stock{
			Symbol:  text(0),
			LTP:     text(1),
			Change:  text(2),
			Percent: text(3),
			High:    text(4),
			Low:     text(5),
			Volume:  text(6),
		}
		stocks = append(stocks, stock)

	})

	c.Visit("https://merolagani.com/LatestMarket.aspx")

	for _, s := range stocks {
		fmt.Printf("%-8s LTP:%-10s Change:%-6s %%:%-6s High:%-8s Low:%-8s Vol:%s\n",
			s.Symbol, s.LTP, s.Change, s.Percent, s.High, s.Low, s.Volume)
	}
}
