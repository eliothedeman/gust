package main

import (
	"strconv"

	"github.com/eliothedeman/gust"
)

// Model is the entire counter state. Update replaces it rather than mutating
// it in place, which keeps transitions easy to test.
type Model struct {
	Count int
	Step  int
	Error string
}

// Msg is the closed set of events accepted by the counter.
type Msg interface{ counterMsg() }

type incrementMsg struct{}
type decrementMsg struct{}
type resetMsg struct{}
type stepInputMsg struct{ value string }

func (incrementMsg) counterMsg() {}
func (decrementMsg) counterMsg() {}
func (resetMsg) counterMsg()     {}
func (stepInputMsg) counterMsg() {}

func initModel() (Model, gust.Cmd[Msg]) {
	return Model{Step: 1}, nil
}

func update(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
	switch msg := msg.(type) {
	case incrementMsg:
		model.Count += model.Step
		model.Error = ""
	case decrementMsg:
		model.Count -= model.Step
		model.Error = ""
	case resetMsg:
		model.Count = 0
		model.Error = ""
	case stepInputMsg:
		step, err := strconv.Atoi(msg.value)
		if err != nil || step <= 0 {
			model.Error = "Step must be a positive integer."
			return model, nil
		}
		model.Step = step
		model.Error = ""
	}
	return model, nil
}

func view(model Model, send gust.Dispatch[Msg]) gust.VNode {
	return gust.Main(gust.Props{gust.Class("elm-app")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("Example 01 · pure ELM")),
		gust.H1(nil, gust.Text("Counter")),
		gust.P(gust.Props{gust.Class("lede")}, gust.Text("One model, typed messages, and a pure update function. No signals or effects are needed.")),
		gust.Section(gust.Props{gust.Class("card counter-card"), gust.AriaLabel("Counter demo")},
			gust.Div(gust.Props{gust.Class("counter-value"), gust.AriaLive("polite")}, gust.Text(strconv.Itoa(model.Count))),
			gust.Div(gust.Props{gust.Class("button-row")},
				gust.Button(gust.Props{gust.OnClick(func() { send(decrementMsg{}) })}, gust.Text("−")),
				gust.Button(gust.Props{gust.OnClick(func() { send(incrementMsg{}) })}, gust.Text("+")),
				gust.Button(gust.Props{gust.Class("secondary"), gust.OnClick(func() { send(resetMsg{}) })}, gust.Text("Reset")),
			),
			gust.Label(gust.Props{gust.Class("field")},
				gust.Span(nil, gust.Text("Step")),
				gust.Input(gust.Props{
					gust.Type("number"),
					gust.Min(1),
					gust.Value(strconv.Itoa(model.Step)),
					gust.OnInput(func(event gust.Event) { send(stepInputMsg{value: event.Value}) }),
				}),
			),
			gust.When(model.Error != "", gust.P(gust.Props{gust.Class("error"), gust.Role("alert")}, gust.Text(model.Error))),
		),
		gust.Pre(gust.Props{gust.Class("code-card")}, gust.Text("Model → Msg → Update → Model + Cmd → View")),
	)
}

func newProgram() gust.Program[Model, Msg] {
	return gust.Program[Model, Msg]{Init: initModel, Update: update, View: view}
}
