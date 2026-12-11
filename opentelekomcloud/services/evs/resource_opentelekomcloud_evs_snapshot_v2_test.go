package evs

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestEvsSnapshotV2ExtendedRead(t *testing.T) {
	for _, present := range []bool{true, false} {
		t.Run(map[bool]string{true: "present", false: "absent"}[present], func(t *testing.T) {
			body := `{"snapshot":{"id":"snapshot","volume_id":"disk","name":"name","status":"available","size":12}}`
			if present {
				body = `{"snapshot":{"id":"snapshot","volume_id":"disk","name":"name","status":"available","size":12,
					"service_type":"EVS","os-extended-snapshot-attributes:project_id":"project",
					"os-extended-snapshot-attributes:progress":"100%"}}`
			}
			config := evsTestConfig(t, "v2", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/project/cloudsnapshots/snapshot" {
					t.Errorf("unexpected snapshot query: %s %s", r.Method, r.URL)
				}
				evsTestResponse(t, w, body)
			})
			res := ResourceEvsSnapshotV2()
			d := schema.TestResourceDataRaw(t, res.Schema, nil)
			d.SetId("snapshot")
			for _, key := range []string{"service_type", "project_id", "progress"} {
				if err := d.Set(key, "stale"); err != nil {
					t.Fatal(err)
				}
			}
			if diags := res.ReadContext(context.Background(), d, config); diags.HasError() {
				t.Fatal(diags)
			}
			for key, value := range map[string]string{"service_type": "EVS", "project_id": "project", "progress": "100%"} {
				if !present {
					value = ""
				}
				if d.Get(key) != value {
					t.Errorf("%s was not refreshed: %#v", key, d.Get(key))
				}
			}
			if d.Get("volume_id") != "disk" || d.Get("status") != "available" || d.Id() != "snapshot" {
				t.Fatalf("existing snapshot mappings changed: %#v", d.State())
			}
		})
	}
}

func TestEvsSnapshotV2ReadErrors(t *testing.T) {
	for _, status := range []int{400, 403, 404, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			config := evsTestConfig(t, "v2", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			})
			res := ResourceEvsSnapshotV2()
			d := schema.TestResourceDataRaw(t, res.Schema, nil)
			d.SetId("snapshot")
			diags := res.ReadContext(context.Background(), d, config)
			if diags.HasError() != (status != 404) || (d.Id() == "") != (status == 404) {
				t.Fatalf("unexpected error/not-found behavior: %s %v", d.Id(), diags)
			}
		})
	}
}
