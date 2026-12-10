package acceptance

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func getEvsRecycleBinActionVolume(config *cfg.Config, state *terraform.ResourceState) (interface{}, error) {
	client, err := config.BlockStorageV3Client(env.OS_REGION_NAME)
	if err != nil {
		return nil, fmt.Errorf("error creating EVS client: %w", err)
	}
	return recyclebin.Get(client, state.Primary.Attributes["volume_id"])
}

func TestAccEvsRecycleBinVolumeDeleteV3_basic(t *testing.T) {
	if os.Getenv("OS_EVS_RECYCLE_BIN_VOLUME_ID") == "" {
		t.Skip("OS_EVS_RECYCLE_BIN_VOLUME_ID is required for recycle bin delete test")
	}
	var volume recyclebin.Volume
	rc := common.InitResourceCheck(
		"opentelekomcloud_evs_recycle_bin_volume_delete_v3.test",
		&volume,
		getEvsRecycleBinActionVolume,
	)
	id := os.Getenv("OS_EVS_RECYCLE_BIN_VOLUME_ID")
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{{
			Config: testAccEvsRecycleBinVolumeDeleteV3Basic(id),
		}},
	})
}

func testAccEvsRecycleBinVolumeDeleteV3Basic(id string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_evs_recycle_bin_volume_delete_v3" "test" {
  volume_id = "%s"
}
`, id)
}
