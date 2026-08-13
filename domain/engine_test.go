package domain

import (
	"encoding/json"
	"testing"
)

func TestNoticeWindowLifecycle(t *testing.T) {
	engine := NewNoticeWindow()
	if err := engine.OpenChannel(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterNotice(NoticeWindowRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.OpenNotice("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.CloseNotice("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountPending(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseChannel(); err != nil {
		t.Fatal(err)
	}
}

func TestNoticeWindowPrioritiesAndExport(t *testing.T) {
	engine := NewNoticeWindow()
	_ = engine.RegisterNotice(NoticeWindowRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterNotice(NoticeWindowRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeNotice("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportNotices()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestNoticeWindowRejectsInvalidOperations(t *testing.T) {
	engine := NewNoticeWindow()
	if err := engine.RegisterNotice(NoticeWindowRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterNotice(NoticeWindowRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterNotice(NoticeWindowRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.CloseNotice("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeNotice("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
