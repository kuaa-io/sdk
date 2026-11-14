package generator

import (
	"strings"
	"testing"
)

// A request body nested in another is written out as a shape, because the
// request models are not PHP classes; a model that holds itself stops at a
// plain array.
func TestPHPShapeWritesNestedBodiesOut(t *testing.T) {
	inner := &Model{Name: "Inner", Input: true, Fields: []*Field{
		{Wire: "id", Type: &TypeRef{Kind: "string"}, Required: true},
		{Wire: "self", Type: &TypeRef{Kind: "model", Model: "Inner"}},
	}}
	outer := &Model{Name: "Outer", Input: true, Fields: []*Field{
		{Wire: "items", Type: &TypeRef{Kind: "array", Items: &TypeRef{Kind: "model", Model: "Inner"}}},
		{Wire: "tags", Type: &TypeRef{Kind: "map", Items: &TypeRef{Kind: "string"}}, Nullable: true},
	}}
	ir := &IR{Models: []*Model{inner, outer}}
	got := phpShape(ir, outer)
	want := "array{items?: list<array{id: string, self?: array<string, mixed>}>, tags?: array<string, string>|null}"
	if got != want {
		t.Fatalf("shape\n got %s\nwant %s", got, want)
	}
}

// A list field is renumbered from zero, a map keeps its keys.
func TestPHPConvertKeepsListsListsAndMapsMaps(t *testing.T) {
	item := &TypeRef{Kind: "model", Model: "Tag"}
	list := phpConvert(&TypeRef{Kind: "array", Items: item}, "$x")
	if !strings.HasPrefix(list, "array_values(array_map(") {
		t.Fatalf("a list is not renumbered: %s", list)
	}
	m := phpConvert(&TypeRef{Kind: "map", Items: item}, "$x")
	if strings.Contains(m, "array_values") || !strings.HasPrefix(m, "array_map(") {
		t.Fatalf("a map lost its keys: %s", m)
	}
}
