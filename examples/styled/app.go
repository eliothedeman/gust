package main

import "github.com/eliothedeman/gust"

func view(active bool, toggle func()) gust.VNode {
	statusText := "Status: inactive"
	buttonText := "Activate"
	statusBackground := "#fee2e2"
	statusColor := "#991b1b"
	statusOpacity := "0.7"
	statusTransform := "translateY(4px)"
	if active {
		statusText = "Status: active"
		buttonText = "Deactivate"
		statusBackground = "#dcfce7"
		statusColor = "#166534"
		statusOpacity = "1"
		statusTransform = "translateY(0)"
	}

	return gust.Main(gust.Props{
		gust.Style(gust.CSSStyle{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           gust.Px(16),
			BoxSizing:     "border-box",
			Width:         gust.Percent(100),
			MinHeight:     gust.Percent(100),
			Margin:        gust.Px(0),
			Padding:       gust.Px(24),
			Background:    "#f8fafc",
			Color:         "#0f172a",
			FontFamily:    "system-ui, sans-serif",
		}),
	},
		gust.H1(gust.Props{
			gust.Class("styled-title"),
		}, gust.Text("Go-native styles")),
		gust.P(gust.Props{
			gust.Class("styled-note"),
		}, gust.Text("Inline styles and init-registered classes.")),
		gust.Button(gust.Props{
			gust.Type("button"),
			gust.AriaPressed(active),
			gust.Style(gust.CSSStyle{
				Padding:      gust.Px(12),
				Border:       "1px solid #2563eb",
				BorderRadius: gust.Px(6),
				Background:   "#2563eb",
				Color:        "#ffffff",
				Cursor:       "pointer",
			}),
			gust.OnClick(toggle),
		}, gust.Text(buttonText)),
		gust.Section(gust.Props{
			gust.Role("status"),
			gust.AriaLive("polite"),
			gust.Style(gust.CSSStyle{
				Padding:      gust.Px(16),
				BorderRadius: gust.Px(8),
				Background:   statusBackground,
				Color:        statusColor,
				Opacity:      statusOpacity,
				Transform:    statusTransform,
			}),
		}, gust.Text(statusText)),
	)
}
