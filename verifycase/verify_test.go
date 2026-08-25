package verifycase

import (
	"testing"
	"time"

	"medgas/internal/pipe"
	"medgas/internal/ward"
)

func TestMgPipeSectionMappingFresh(t *testing.T) {
	mapping := ward.NewMapping("ward-default")
	registry := pipe.NewSectionRegistry(mapping)
	wardThree := "ward-3"
	section := pipe.Section{ID: "sec-new", Name: "三号楼", Zone: "C"}
	if err := registry.AttachSection(section, wardThree); err != nil {
		t.Fatal(err)
	}
	route := pipe.NewRoute(registry, ward.NewUsageLedger())
	book := route.BookUsage("sec-new", 12.5, time.Now())
	if book.WardID != wardThree {
		t.Fatalf("usage booked to %s, want %s", book.WardID, wardThree)
	}
}
