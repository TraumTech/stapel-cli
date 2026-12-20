package app

import (
	"context"
	"errors"
	"testing"

	"github.com/TraumTech/stapel-go/observability"
	"github.com/TraumTech/stapel-go/observability/apitest"
	"github.com/urfave/cli/v3"
)

func TestInstrumentCommandsWrapsLeafActionWithSpan(t *testing.T) {
	obs := apitest.NewObserver()
	wantErr := errors.New("boom")
	leaf := &cli.Command{Name: "sync", Action: func(context.Context, *cli.Command) error {
		return wantErr
	}}
	group := &cli.Command{Name: "protocols", Commands: []*cli.Command{leaf}}

	instrumentCommands(obs, []*cli.Command{group}, "")

	if err := leaf.Action(context.Background(), leaf); !errors.Is(err, wantErr) {
		t.Fatalf("the command error must pass through the wrapper, got %v", err)
	}
	if len(obs.Tracer.Spans) != 1 {
		t.Fatalf("expected one span, got %d", len(obs.Tracer.Spans))
	}
	span := obs.Tracer.Spans[0]
	if span.Name != "protocols sync" {
		t.Fatalf("span name = %q, expected the command path %q", span.Name, "protocols sync")
	}
	if !span.Ended {
		t.Fatal("the span must end together with the command")
	}
	if len(span.Errors) != 1 || !errors.Is(span.Errors[0], wantErr) {
		t.Fatalf("the command error must reach the span, got %v", span.Errors)
	}
	if span.Status != observability.SpanStatusError {
		t.Fatalf("span status = %v, expected Error", span.Status)
	}
}

func TestInstrumentCommandsSkipsCommandsWithoutAction(t *testing.T) {
	obs := apitest.NewObserver()
	group := &cli.Command{Name: "protocols"}

	instrumentCommands(obs, []*cli.Command{group}, "")

	if group.Action != nil {
		t.Fatal("a command without an Action needs no wrapper")
	}
}

func TestLogLevelFromEnvDefaultsToWarn(t *testing.T) {
	t.Setenv(envLogLevel, "")
	if got := logLevelFromEnv(); got != observability.LevelWarn {
		t.Fatalf("default level = %v, expected WARN", got)
	}

	t.Setenv(envLogLevel, "DEBUG")
	if got := logLevelFromEnv(); got != observability.LevelDebug {
		t.Fatalf("level from the environment = %v, expected DEBUG", got)
	}
}
