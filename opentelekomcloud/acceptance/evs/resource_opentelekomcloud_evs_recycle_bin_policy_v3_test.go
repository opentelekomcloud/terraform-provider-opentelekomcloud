package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func getEvsRecycleBinPolicy(config *cfg.Config, _ *terraform.ResourceState) (interface{}, error) {
	client, err := config.BlockStorageV3Client(env.OS_REGION_NAME)
	if err != nil {
		return nil, err
	}
	policy, err := recyclebin.GetPolicy(client)
	if err != nil {
		return nil, err
	}
	if !policy.Switch {
		// Destruction disables the singleton policy; its API object is retained.
		return nil, golangsdk.ErrDefault404{}
	}
	return policy, nil
}

func TestAccEvsRecycleBinPolicyV3_basic(t *testing.T) {
	common.TestAccPreCheck(t)
	config := common.TestAccProvider.Meta().(*cfg.Config)
	client, err := config.BlockStorageV3Client(env.OS_REGION_NAME)
	if err != nil {
		t.Fatal(err)
	}
	volumes, err := recyclebin.List(client, recyclebin.ListOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if len(volumes) != 0 {
		t.Fatal("policy acceptance test requires an empty recycle bin")
	}
	original, err := recyclebin.GetPolicy(client)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := recyclebin.UpdatePolicy(client, recyclebin.UpdatePolicyOpts{
			Switch: pointerto.Bool(original.Switch), ThresholdTime: pointerto.Int(original.ThresholdTime),
			KeepTime: pointerto.Int(original.KeepTime),
		})
		if err != nil {
			t.Errorf("restoring original recycle bin policy: %s", err)
		}
	})

	var policy recyclebin.Policy
	const name = "opentelekomcloud_evs_recycle_bin_policy_v3.test"
	rc := common.InitResourceCheck(name, &policy, getEvsRecycleBinPolicy)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsRecycleBinPolicyV3(7, 7),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(name, "switch", "true"),
					resource.TestCheckResourceAttr(name, "threshold_time", "7"),
					resource.TestCheckResourceAttr(name, "keep_time", "7"),
				),
			},
			{
				Config: testAccEvsRecycleBinPolicyV3(8, 9),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(name, "threshold_time", "8"),
					resource.TestCheckResourceAttr(name, "keep_time", "9"),
				),
			},
			{ResourceName: name, ImportState: true, ImportStateVerify: true},
			{Config: testAccEvsRecycleBinPolicyV3(8, 9), PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

func testAccEvsRecycleBinPolicyV3(threshold, keep int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_evs_recycle_bin_policy_v3" "test" {
  switch         = true
  threshold_time = %d
  keep_time      = %d
}
`, threshold, keep)
}
