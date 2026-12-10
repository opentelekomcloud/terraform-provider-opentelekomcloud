package acceptance

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
)

func TestAccLTSLogCollectionSwitchV2_basic(t *testing.T) {
	const resourceName = "opentelekomcloud_lts_log_collection_switch_v2.test"
	var enabledID string

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		// Destroy only removes the action from state. The final step disables log collection beyond the free quota.
		// lintignore:AT001
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: testAccLTSLogCollectionSwitchV2Config("enable", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "action", "enable"),
					resource.TestCheckResourceAttrWith(resourceName, "id", func(id string) error {
						enabledID = id
						return nil
					}),
				),
			},
			{
				Config:      testAccLTSLogCollectionSwitchV2Config("disable", false),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`action can't be updated, enable -> disable`),
			},
			{
				Config: testAccLTSLogCollectionSwitchV2Config("disable", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "action", "disable"),
					resource.TestCheckResourceAttrWith(resourceName, "id", func(id string) error {
						if id == enabledID {
							return fmt.Errorf("expected the disable action to replace resource %q", id)
						}
						return nil
					}),
				),
			},
		},
	})
}

func testAccLTSLogCollectionSwitchV2Config(action string, forceNew bool) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_lts_log_collection_switch_v2" "test" {
  action           = %q
  enable_force_new = "%t"
}
`, action, forceNew)
}
