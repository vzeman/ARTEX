package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

// A model copies example.com from its own examples. It must not become an asset
// or scope, unless the operator declared it for the task.
func TestDocumentationDomainIsNotATarget(t *testing.T) {
	d := testDB(t)
	t.Cleanup(func() { _ = d.Close() })
	task, err := d.CreateTaskWithOptions("doc domain", "placeholder guard", db.TaskCreateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.DeleteTask(task.ID) })
	tools := NewToolSet(d.Exploration(task.ExplorationID), "worker-1")
	tools.SetTaskID(task.ID)
	tools.SetAssetStore(d.Assets(), d.Companies())
	insert := func() string {
		t.Helper()
		in, _ := json.Marshal(map[string]any{"assets": []map[string]any{{"type": "subdomain", "domain": "api.example.com"}}})
		res, err := tools.insertAssets().Call(context.Background(), in, nil)
		if err != nil {
			t.Fatal(err)
		}
		return res.Flatten()
	}
	if out := insert(); !strings.Contains(out, "documentation placeholder") {
		t.Fatalf("placeholder asset accepted: %s", out)
	}
	if _, err := d.Assets().AddOperatorScope(task.ID, "root_domain", "example.com", "lab"); err != nil {
		t.Fatal(err)
	}
	if out := insert(); strings.Contains(out, "documentation placeholder") {
		t.Fatalf("operator-declared domain refused: %s", out)
	}
	assets, total, err := d.Assets().TaskLinkedAssetsForOverview(task.ID, 50)
	if err != nil || total == 0 || len(assets) != total {
		t.Fatalf("overview assets = %v (total %d), %v", assets, total, err)
	}
}

func TestIsDocumentationDomain(t *testing.T) {
	for d, want := range map[string]bool{"example.com": true, "API.Example.org.": true, "notexample.com": false, "example.com.evil.lab": false, "shop.test": false, "juice.example": false} {
		if got := db.IsDocumentationDomain(d); got != want {
			t.Errorf("IsDocumentationDomain(%q) = %v", d, got)
		}
	}
}
