package acceptance

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
)

func TestAccEvsRecycleBinVolumeV3_dataSource(t *testing.T) {
	id := os.Getenv("OS_EVS_RECYCLE_BIN_VOLUME_ID")
	if id == "" {
		t.Skip("OS_EVS_RECYCLE_BIN_VOLUME_ID must identify an existing recycled disk for this read-only test")
	}
	const name = "data.opentelekomcloud_evs_recycle_bin_volume_v3.test"
	dc := common.InitDataSourceCheck(name)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccEvsRecycleBinVolumeV3DataSource(id),
				Check: resource.ComposeTestCheckFunc(
					dc.CheckResourceExists(),
					resource.TestCheckResourceAttr(name, "volume_id", id),
					resource.TestCheckResourceAttr(name, "id", id),
					resource.TestCheckResourceAttrSet(name, "status"),
				),
			},
			{Config: testAccEvsRecycleBinVolumeV3DataSource(id), PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

func testAccEvsRecycleBinVolumeV3DataSource(id string) string {
	return fmt.Sprintf(`
data "opentelekomcloud_evs_recycle_bin_volume_v3" "test" {
  volume_id = "%s"
}
`, id)
}
