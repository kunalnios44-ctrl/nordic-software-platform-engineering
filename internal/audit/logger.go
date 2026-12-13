package audit

import (
	"log/slog"
	"time"
)

type Event struct {
	Timestamp time.Time
	Actor     string
	Action    string
	Resource  string
	Outcome   string
	RequestID string
	Detail    string
}

type Logger struct {
	log *slog.Logger
}

func NewLogger(log *slog.Logger) *Logger {
	if log == nil {
		log = slog.Default()
	}
	return &Logger{log: log}
}

func (l *Logger) Record(ev Event) {
	ts := ev.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	l.log.Info(
		"audit_event",
		slog.Time("timestamp", ts),
		slog.String("actor", ev.Actor),
		slog.String("action", ev.Action),
		slog.String("resource", ev.Resource),
		slog.String("outcome", ev.Outcome),
		slog.String("request_id", ev.RequestID),
		slog.String("detail", ev.Detail),
	)
}
