package otelbenchmark

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type WorkRequest struct {
	UserID    string
	Operation string
	Priority  int
	DryRun    bool
	Tags      []string
}

func DoWork(ctx context.Context, req WorkRequest) error {
	span := trace.SpanFromContext(ctx)

	span.SetAttributes(
		attribute.String("user.id", req.UserID),
		attribute.String("operation", req.Operation),
		attribute.Int("priority", req.Priority),
	)

	if req.DryRun {
		span.SetAttributes(attribute.Bool("dry_run", true))
		return nil
	}

	if req.Priority > 5 {
		span.SetAttributes(attribute.String("priority.level", "high"))
		span.AddEvent("high_priority_request")
	} else if req.Priority > 2 {
		span.SetAttributes(attribute.String("priority.level", "medium"))
	} else {
		span.SetAttributes(attribute.String("priority.level", "low"))
	}

	if len(req.Tags) > 0 {
		span.SetAttributes(attribute.StringSlice("tags", req.Tags))
		if len(req.Tags) > 3 {
			span.AddEvent("many_tags", trace.WithAttributes(
				attribute.Int("tag_count", len(req.Tags)),
			))
		}
	}

	switch req.Operation {
	case "read":
		span.SetAttributes(attribute.String("access.mode", "readonly"))
	case "write":
		span.SetAttributes(
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
		)
	case "delete":
		span.SetAttributes(
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
			attribute.Bool("access.destructive", true),
		)
		span.AddEvent("destructive_operation")
	}

	sum := 0
	for i := 0; i < 100; i++ {
		sum += i
	}

	return nil
}

var attrPool = sync.Pool{
	New: func() any {
		s := make([]attribute.KeyValue, 0, 8)
		return &s
	},
}

func DoWorkSyncPool(ctx context.Context, req WorkRequest) error {
	span := trace.SpanFromContext(ctx)

	attrsp := attrPool.Get().(*[]attribute.KeyValue)
	attrs := (*attrsp)[:0]

	attrs = append(attrs,
		attribute.String("user.id", req.UserID),
		attribute.String("operation", req.Operation),
		attribute.Int("priority", req.Priority),
	)

	if req.DryRun {
		attrs = append(attrs, attribute.Bool("dry_run", true))
		span.SetAttributes(attrs...)
		*attrsp = attrs
		attrPool.Put(attrsp)
		return nil
	}

	if req.Priority > 5 {
		attrs = append(attrs, attribute.String("priority.level", "high"))
		span.AddEvent("high_priority_request")
	} else if req.Priority > 2 {
		attrs = append(attrs, attribute.String("priority.level", "medium"))
	} else {
		attrs = append(attrs, attribute.String("priority.level", "low"))
	}

	if len(req.Tags) > 0 {
		attrs = append(attrs, attribute.StringSlice("tags", req.Tags))
		if len(req.Tags) > 3 {
			span.AddEvent("many_tags", trace.WithAttributes(
				attribute.Int("tag_count", len(req.Tags)),
			))
		}
	}

	switch req.Operation {
	case "read":
		attrs = append(attrs, attribute.String("access.mode", "readonly"))
	case "write":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
		)
	case "delete":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
			attribute.Bool("access.destructive", true),
		)
		span.AddEvent("destructive_operation")
	}

	span.SetAttributes(attrs...)
	*attrsp = attrs
	attrPool.Put(attrsp)

	sum := 0
	for i := 0; i < 100; i++ {
		sum += i
	}

	return nil
}

func DoWorkNoEvents(ctx context.Context, req WorkRequest) error {
	span := trace.SpanFromContext(ctx)

	attrsp := attrPool.Get().(*[]attribute.KeyValue)
	attrs := (*attrsp)[:0]

	attrs = append(attrs,
		attribute.String("user.id", req.UserID),
		attribute.String("operation", req.Operation),
		attribute.Int("priority", req.Priority),
	)

	if req.DryRun {
		attrs = append(attrs, attribute.Bool("dry_run", true))
		span.SetAttributes(attrs...)
		*attrsp = attrs
		attrPool.Put(attrsp)
		return nil
	}

	if req.Priority > 5 {
		attrs = append(attrs, attribute.String("priority.level", "high"))
	} else if req.Priority > 2 {
		attrs = append(attrs, attribute.String("priority.level", "medium"))
	} else {
		attrs = append(attrs, attribute.String("priority.level", "low"))
	}

	if len(req.Tags) > 0 {
		attrs = append(attrs, attribute.StringSlice("tags", req.Tags))
		if len(req.Tags) > 3 {
			attrs = append(attrs, attribute.Int("tag_count", len(req.Tags)))
		}
	}

	switch req.Operation {
	case "read":
		attrs = append(attrs, attribute.String("access.mode", "readonly"))
	case "write":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
		)
	case "delete":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
			attribute.Bool("access.destructive", true),
		)
	}

	span.SetAttributes(attrs...)
	*attrsp = attrs
	attrPool.Put(attrsp)

	sum := 0
	for i := 0; i < 100; i++ {
		sum += i
	}

	return nil
}

func DoWorkExplicitSpan(span trace.Span, req WorkRequest) error {
	span.SetAttributes(
		attribute.String("user.id", req.UserID),
		attribute.String("operation", req.Operation),
		attribute.Int("priority", req.Priority),
	)

	if req.DryRun {
		span.SetAttributes(attribute.Bool("dry_run", true))
		return nil
	}

	if req.Priority > 5 {
		span.SetAttributes(attribute.String("priority.level", "high"))
		span.AddEvent("high_priority_request")
	} else if req.Priority > 2 {
		span.SetAttributes(attribute.String("priority.level", "medium"))
	} else {
		span.SetAttributes(attribute.String("priority.level", "low"))
	}

	if len(req.Tags) > 0 {
		span.SetAttributes(attribute.StringSlice("tags", req.Tags))
		if len(req.Tags) > 3 {
			span.AddEvent("many_tags", trace.WithAttributes(
				attribute.Int("tag_count", len(req.Tags)),
			))
		}
	}

	switch req.Operation {
	case "read":
		span.SetAttributes(attribute.String("access.mode", "readonly"))
	case "write":
		span.SetAttributes(
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
		)
	case "delete":
		span.SetAttributes(
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
			attribute.Bool("access.destructive", true),
		)
		span.AddEvent("destructive_operation")
	}

	sum := 0
	for i := 0; i < 100; i++ {
		sum += i
	}

	return nil
}

func DoWorkPrealloc(ctx context.Context, req WorkRequest) error {
	span := trace.SpanFromContext(ctx)

	// Estimate: 3 base + 1 priority.level + 1 tags + 3 operation = 8 max
	attrs := make([]attribute.KeyValue, 0, 8)
	attrs = append(attrs,
		attribute.String("user.id", req.UserID),
		attribute.String("operation", req.Operation),
		attribute.Int("priority", req.Priority),
	)

	if req.DryRun {
		attrs = append(attrs, attribute.Bool("dry_run", true))
		span.SetAttributes(attrs...)
		return nil
	}

	if req.Priority > 5 {
		attrs = append(attrs, attribute.String("priority.level", "high"))
		span.AddEvent("high_priority_request")
	} else if req.Priority > 2 {
		attrs = append(attrs, attribute.String("priority.level", "medium"))
	} else {
		attrs = append(attrs, attribute.String("priority.level", "low"))
	}

	if len(req.Tags) > 0 {
		attrs = append(attrs, attribute.StringSlice("tags", req.Tags))
		if len(req.Tags) > 3 {
			span.AddEvent("many_tags", trace.WithAttributes(
				attribute.Int("tag_count", len(req.Tags)),
			))
		}
	}

	switch req.Operation {
	case "read":
		attrs = append(attrs, attribute.String("access.mode", "readonly"))
	case "write":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
		)
	case "delete":
		attrs = append(attrs,
			attribute.String("access.mode", "readwrite"),
			attribute.Bool("access.mutating", true),
			attribute.Bool("access.destructive", true),
		)
		span.AddEvent("destructive_operation")
	}

	span.SetAttributes(attrs...)

	sum := 0
	for i := 0; i < 100; i++ {
		sum += i
	}

	return nil
}
