package journal

import (
	"testing"

	"github.com/wyw14/cry-117/internal/model"
)

func TestStorePersistsEventsAndSnapshots(t *testing.T) {
	root := t.TempDir()
	store, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	event, err := store.Append("sample", "line", model.NewOperationID(), map[string]int{"value": 7})
	if err != nil {
		t.Fatal(err)
	}
	if event.Sequence != 1 || store.LastSequence() != 1 {
		t.Fatalf("unexpected sequence %d", event.Sequence)
	}
	if err := store.SaveSnapshot("state", map[string]int{"value": 9}); err != nil {
		t.Fatal(err)
	}
	if !store.SnapshotExists("state") {
		t.Fatal("snapshot was not committed")
	}
	var state map[string]int
	if _, err := store.LoadSnapshot("state", &state); err != nil {
		t.Fatal(err)
	}
	if state["value"] != 9 {
		t.Fatalf("unexpected snapshot value %d", state["value"])
	}
	reopened, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.LastSequence() != 1 || len(reopened.Events(0)) != 1 {
		t.Fatal("journal did not reload its committed event")
	}
}

func TestReplayerDispatchesPayload(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append("number", "sample", "", map[string]int{"value": 11}); err != nil {
		t.Fatal(err)
	}
	replayer := NewReplayer(store)
	observed := 0
	if err := replayer.Register("number", func(event model.Event) error {
		payload, err := DecodePayload[map[string]int](event)
		observed = payload["value"]
		return err
	}); err != nil {
		t.Fatal(err)
	}
	last, err := replayer.Replay(0)
	if err != nil {
		t.Fatal(err)
	}
	if last != 1 || observed != 11 {
		t.Fatalf("unexpected replay last=%d observed=%d", last, observed)
	}
}
