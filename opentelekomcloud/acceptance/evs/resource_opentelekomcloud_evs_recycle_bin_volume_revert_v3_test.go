package acceptance

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
)

func TestAccEvsRecycleBinVolumeRevertV3_basic(t *testing.T) {
	if os.Getenv("OS_EVS_RECYCLE_BIN_VOLUME_ID") == "" {
		t.Skip("OS_EVS_RECYCLE_BIN_VOLUME_ID is required for recycle bin revert test")
	}
	var volume recyclebin.Volume
	rc := common.InitResourceCheck(
		"opentelekomcloud_evs_recycle_bin_volume_revert_v3.test",
		&volume,
		getEvsRecycleBinActionVolume,
	)
	id := os.Getenv("OS_EVS_RECYCLE_BIN_VOLUME_ID")
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{{
			Config: testAccEvsRecycleBinVolumeRevertV3Basic(id),
		}},
	})
}

func testAccEvsRecycleBinVolumeRevertV3Basic(id string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_evs_recycle_bin_volume_revert_v3" "test" {
  volume_id = "%s"
}
`, id)
}
