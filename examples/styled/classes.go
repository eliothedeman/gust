package main

import "github.com/eliothedeman/gust"

func init() {
	gust.RegisterClass("styled-title", gust.CSSStyle{
		Margin:     gust.Px(0),
		FontSize:   gust.Px(32),
		LineHeight: "1.2",
		Color:      "#1d4ed8",
	})
	gust.RegisterClass("styled-note", "margin:0;color:#475569;")
}
