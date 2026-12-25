//go:build !(js && wasm)

package main

import (
	"errors"
	"testing"

	"github.com/eliothedeman/gust"
)

func TestMetricHistoryAndStatus(t *testing.T) {
	model, cmd := initModel()
	if cmd != nil || model.Status != string(gust.SSEConnecting) {
		t.Fatalf("init = %+v, %v", model, cmd)
	}
	model, _ = update(model, streamFailedMsg{err: errors.New("offline")})
	model, _ = update(model, streamStatusMsg{status: gust.SSEStatus{State: gust.SSEOpen}})
	if model.Error != "" || model.Status != string(gust.SSEOpen) {
		t.Fatalf("open status did not clear the error: %+v", model)
	}
	for i := range metricHistoryLimit + 3 {
		model, _ = update(model, metricReceivedMsg{metric: Metric{Value: i}})
	}
	if len(model.Metrics) != metricHistoryLimit || model.Metrics[0].Value != 3 || model.Metrics[len(model.Metrics)-1].Value != metricHistoryLimit+2 {
		t.Fatalf("bounded history = %+v", model.Metrics)
	}
	model, _ = update(model, clearMetricsMsg{})
	if len(model.Metrics) != 0 {
		t.Fatalf("clear left %+v", model.Metrics)
	}
}

func TestMetricsSubscriptionHasStableKey(t *testing.T) {
	subs := subscriptions(Model{})
	if len(subs) != 1 || subs[0].Key != "metrics-stream" || subs[0].Run == nil {
		t.Fatalf("subscriptions = %+v", subs)
	}
}
