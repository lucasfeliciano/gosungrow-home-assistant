package cmd

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestResourceOwnershipRequiresExactProof(t *testing.T) {
	bytes := []byte("custom card source")
	hash := sha256.Sum256(bytes)
	full := hex.EncodeToString(hash[:])
	url := "/local/gosungrow/gosungrow-dashboard-cards." + full[:12] + ".js"
	client := &haWSClient{}
	client.setResourceProof(url, full, nil)
	for _, tc := range []struct {
		url   string
		owned bool
	}{
		{url, true}, {"data:text/javascript;base64," + base64.StdEncoding.EncodeToString(bytes), true},
		{url + "?query", false}, {"https://unrelated.example" + url, false},
		{"data:text/javascript;base64,Zm9v", false}, {"data:text/javascript;base64,!!!", false},
		{"/local/gosungrow/gosungrow-energy-flow-card-v2.js", false},
	} {
		if got := client.ownsResource(haResourceMetadata{URL: tc.url}); got != tc.owned {
			t.Fatalf("ownership=%t, want %t", got, tc.owned)
		}
	}
	if validAssetProof(url, "short") {
		t.Fatal("invalid persisted hash trusted")
	}
}

func TestResourceRollbackPreservesConcurrentChanges(t *testing.T) {
	expected := haResourceMetadata{ID: "ours", URL: "/local/canonical.js", ResourceType: "module"}
	for _, scenario := range []string{"updated", "deleted", "created"} {
		t.Run(scenario, func(t *testing.T) {
			current := []haResourceMetadata{{ID: "other", URL: expected.URL, ResourceType: "module"}}
			if scenario == "created" {
				current = append(current, expected)
			}
			if scenario == "updated" {
				changed := expected
				changed.URL = "/local/user-edit.js"
				current = append(current, changed)
			}
			mutations := make(chan string, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()
				if conn.WriteJSON(map[string]any{"type": "auth_required"}) != nil {
					return
				}
				var auth map[string]any
				if conn.ReadJSON(&auth) != nil {
					return
				}
				if conn.WriteJSON(map[string]any{"type": "auth_ok"}) != nil {
					return
				}
				for {
					var request map[string]any
					if conn.ReadJSON(&request) != nil {
						return
					}
					var result any = current
					if request["type"] != "lovelace/resources/list" {
						mutations <- fmt.Sprint(request["type"], ":", request["resource_id"])
						result = map[string]any{}
					}
					if conn.WriteJSON(map[string]any{"id": request["id"], "type": "result", "success": true, "result": result}) != nil {
						return
					}
				}
			}))
			defer server.Close()
			client, err := newHAWSClient(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), "synthetic-token")
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			err = client.RestoreManagedResources(context.Background(), &dashboardResourceChange{Expected: expected, Mutated: true})
			if scenario == "created" {
				if err != nil {
					t.Fatal(err)
				}
				if got := <-mutations; got != "lovelace/resources/delete:ours" {
					t.Fatalf("rollback mutation=%s", got)
				}
			} else if err == nil || !client.resourceConflict {
				t.Fatal("concurrent change did not abort rollback")
			}
			select {
			case mutation := <-mutations:
				t.Fatalf("concurrent resource mutated: %s", mutation)
			default:
			}
		})
	}
}

func TestDashboardPublicAssetDirectoriesRemainTraversable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes")
	}
	root := t.TempDir()
	public := filepath.Join(root, "www", "gosungrow")
	if err := os.MkdirAll(public, 0700); err != nil {
		t.Fatal(err)
	}
	_, _, err := installDashboardCardAsset(filepath.Join("..", "addon", "gosungrow", "assets"), []string{root})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(root, "www"), public} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0755 {
			t.Fatalf("public directory mode=%o", info.Mode().Perm())
		}
	}
}

func FuzzResourceOwnershipRejectsUnprovenURLs(f *testing.F) {
	for _, url := range []string{"data:text/javascript;base64,Zm9v", "data:text/javascript;base64,!!!", "https://cdn.example/gosungrow-energy-flow-card-v2.js", "/local/unrelated.js"} {
		f.Add(url)
	}
	client := &haWSClient{resourceURLs: map[string]bool{"/local/verified.js": true}}
	f.Fuzz(func(t *testing.T, url string) {
		if client.ownsResource(haResourceMetadata{URL: url}) && url != "/local/verified.js" {
			t.Fatal("unproven URL established ownership")
		}
	})
}
