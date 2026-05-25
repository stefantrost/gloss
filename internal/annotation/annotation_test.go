package annotation_test

import (
	"reflect"
	"testing"

	"github.com/stefantrost/gloss/internal/annotation"
)

func TestInsertSingleLine(t *testing.T) {
	lines := []string{
		"# Title",
		"- item a",
		"- item b",
	}
	got := annotation.Insert(lines, 1, 1, "check this item")
	want := []string{
		"# Title",
		"<!-- ANNOTATION_START -->",
		"- item a",
		"<!-- ANNOTATION_END: check this item -->",
		"- item b",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("single line:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestInsertMultiLine(t *testing.T) {
	lines := []string{
		"# Title",
		"- step 1",
		"- step 2",
		"- step 3",
		"end",
	}
	got := annotation.Insert(lines, 1, 3, "these steps need rollback")
	want := []string{
		"# Title",
		"<!-- ANNOTATION_START -->",
		"- step 1",
		"- step 2",
		"- step 3",
		"<!-- ANNOTATION_END: these steps need rollback -->",
		"end",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("multi line:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestInsertAtTop(t *testing.T) {
	lines := []string{"first", "second"}
	got := annotation.Insert(lines, 0, 0, "note on first")
	want := []string{
		"<!-- ANNOTATION_START -->",
		"first",
		"<!-- ANNOTATION_END: note on first -->",
		"second",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("at top:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestInsertAtBottom(t *testing.T) {
	lines := []string{"first", "last"}
	got := annotation.Insert(lines, 1, 1, "note on last")
	want := []string{
		"first",
		"<!-- ANNOTATION_START -->",
		"last",
		"<!-- ANNOTATION_END: note on last -->",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("at bottom:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestParseRoundTrip(t *testing.T) {
	lines := []string{
		"# Plan",
		"- step 1",
		"- step 2",
	}
	annotated := annotation.Insert(lines, 1, 2, "review these steps")
	annotations := annotation.Parse(annotated)
	if len(annotations) != 1 {
		t.Fatalf("expected 1 annotation, got %d", len(annotations))
	}
	a := annotations[0]
	if a.Text != "review these steps" {
		t.Errorf("text: got %q, want %q", a.Text, "review these steps")
	}
	// StartLine should be index of ANNOTATION_START
	if annotated[a.StartLine] != "<!-- ANNOTATION_START -->" {
		t.Errorf("start line %d is not ANNOTATION_START: %q", a.StartLine, annotated[a.StartLine])
	}
}

func TestParseMultipleAnnotations(t *testing.T) {
	lines := []string{"a", "b", "c", "d"}
	l1 := annotation.Insert(lines, 0, 0, "note a")
	l2 := annotation.Insert(l1, 4, 5, "note bc") // b and c are now at 4,5 after first insert
	annotations := annotation.Parse(l2)
	if len(annotations) != 2 {
		t.Fatalf("expected 2 annotations, got %d: %v", len(annotations), annotations)
	}
}
