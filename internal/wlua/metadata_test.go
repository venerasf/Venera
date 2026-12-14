package wlua

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestPublishedMetadataReplacesOldTags(t *testing.T) {
	old := Metad
	t.Cleanup(func() { Metad = old })
	l := lua.NewState()
	defer l.Close()
	l.SetGlobal("Meta", l.NewFunction(Meta))
	if err := l.DoString(`METADATA = {TAGS = {"Old", "OLD", "old"}}; Meta(METADATA)`); err != nil {
		t.Fatal(err)
	}
	if len(Metad.TAGS) != 1 || Metad.TAGS[0] != "Old" {
		t.Fatalf("published tags = %v", Metad.TAGS)
	}
	if err := l.DoString(`METADATA = {INFO = "updated"}; Meta(METADATA)`); err != nil {
		t.Fatal(err)
	}
	if len(Metad.TAGS) != 0 || Metad.INFO != "updated" {
		t.Fatalf("unexpected metadata after replacement: %+v", Metad)
	}
}
