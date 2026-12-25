package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/eliothedeman/gust"
)

const metricsAPI = "http://127.0.0.1:8082/api/events"
const metricHistoryLimit = 12

type Metric struct {
	Value int    `json:"value"`
	At    string `json:"at"`
}

type Model struct {
	Status  string
	Metrics []Metric
	Error   string
}

type Msg interface{ metricsMsg() }

type streamStatusMsg struct{ status gust.SSEStatus }
type metricReceivedMsg struct{ metric Metric }
type streamFailedMsg struct{ err error }
type clearMetricsMsg struct{}

func (streamStatusMsg) metricsMsg()   {}
func (metricReceivedMsg) metricsMsg() {}
func (streamFailedMsg) metricsMsg()   {}
func (clearMetricsMsg) metricsMsg()   {}

func initModel() (Model, gust.Cmd[Msg]) {
	return Model{Status: string(gust.SSEConnecting)}, nil
}

func update(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
	switch msg := msg.(type) {
	case streamStatusMsg:
		model.Status = string(msg.status.State)
		if msg.status.State == gust.SSEOpen {
			model.Error = ""
		}
	case metricReceivedMsg:
		model.Metrics = append(append([]Metric(nil), model.Metrics...), msg.metric)
		if len(model.Metrics) > metricHistoryLimit {
			model.Metrics = model.Metrics[len(model.Metrics)-metricHistoryLimit:]
		}
	case streamFailedMsg:
		model.Error = msg.err.Error()
	case clearMetricsMsg:
		model.Metrics = nil
	}
	return model, nil
}

func subscriptions(_ Model) []gust.Subscription[Msg] {
	return []gust.Subscription[Msg]{gust.SSE[Msg]("metrics-stream", metricsAPI, gust.SSEHandlers[Msg]{
		Event: func(event gust.ServerEvent) (Msg, error) {
			if event.Name != "metric" {
				return nil, fmt.Errorf("unexpected SSE event %q", event.Name)
			}
			var metric Metric
			if err := json.Unmarshal([]byte(event.Data), &metric); err != nil {
				return nil, err
			}
			return metricReceivedMsg{metric: metric}, nil
		},
		Status: func(status gust.SSEStatus) Msg { return streamStatusMsg{status: status} },
		Error:  func(err error) Msg { return streamFailedMsg{err: err} },
	})}
}

func view(model Model, send gust.Dispatch[Msg]) gust.VNode {
	latest := "Waiting for the first measurement…"
	if len(model.Metrics) > 0 {
		latest = strconv.Itoa(model.Metrics[len(model.Metrics)-1].Value)
	}
	recent := make([]Metric, 0, len(model.Metrics))
	for i := len(model.Metrics) - 1; i >= 0; i-- {
		recent = append(recent, model.Metrics[i])
	}
	return gust.Main(gust.Props{gust.Class("elm-app")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("Example 04 · subscriptions")),
		gust.H1(nil, gust.Text("Live metrics")),
		gust.P(gust.Props{gust.Class("lede")}, gust.Text("A keyed subscription owns the SSE connection. Status and data arrive as messages; ordinary updates keep the same stream alive.")),
		gust.Section(gust.Props{gust.Class("card")},
			gust.Div(gust.Props{gust.Class("stream-heading")},
				gust.Span(gust.Props{gust.Class("status " + model.Status), gust.Role("status")}, gust.Text(model.Status)),
				gust.Button(gust.Props{gust.Class("secondary"), gust.OnClick(func() { send(clearMetricsMsg{}) })}, gust.Text("Clear history")),
			),
			gust.Div(gust.Props{gust.Class("latest"), gust.AriaLive("polite")}, gust.Text(latest)),
			gust.When(model.Error != "", gust.P(gust.Props{gust.Class("error"), gust.Role("alert")}, gust.Text(model.Error))),
			gust.Ul(gust.Props{gust.Class("metric-list")}, gust.Map(recent, func(metric Metric) gust.VNode {
				return gust.Li(nil,
					gust.Strong(nil, gust.Text(strconv.Itoa(metric.Value))),
					gust.Time(nil, gust.Text(metric.At)),
				)
			})),
			gust.When(len(recent) == 0, gust.P(gust.Props{gust.Class("empty")}, gust.Text("Events will appear here when the backend connects."))),
		),
		gust.P(gust.Props{gust.Class("hint")}, gust.Text("Run the stream with: go run ./examples/elm-sse/server")),
	)
}

func newProgram() gust.Program[Model, Msg] {
	return gust.Program[Model, Msg]{Init: initModel, Update: update, View: view, Subscriptions: subscriptions}
}
