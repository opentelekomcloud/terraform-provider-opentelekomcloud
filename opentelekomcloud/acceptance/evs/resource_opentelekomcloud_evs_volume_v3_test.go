package acceptance

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common/quotas"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/volumes"

	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

const resourceVolumeV3Name = "opentelekomcloud_evs_volume_v3.volume_1"

func getVolumeResourceFunc(conf *cfg.Config, state *terraform.ResourceState) (interface{}, error) {
	c, err := conf.BlockStorageV3Client(env.OS_REGION_NAME)
	if err != nil {
		return nil, fmt.Errorf("error creating OpenTelekomCloud BlockStorage V3 client: %s", err)
	}
	volume, err := volumes.Get(c, state.Primary.ID).Extract()
	if err != nil {
		return nil, err
	}
	if volume == nil || volume.ID == "" {
		return nil, golangsdk.ErrDefault404{}
	}
	if volume.ID != state.Primary.ID {
		return nil, fmt.Errorf("unexpected EVS volume ID %s for %s", volume.ID, state.Primary.ID)
	}
	return volume, nil
}

func TestAccEvsStorageV3Volume_basic(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)

	t.Parallel()
	quotas.BookMany(t, volumeQuotas(12))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumeBasic,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "name", "volume_1"),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "service_type", "EVS"),
					resource.TestCheckResourceAttrSet(resourceVolumeV3Name, "project_id"),
				),
			},
			{
				Config: testAccEvsStorageV3VolumeUpdate,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "name", "volume_1-updated"),
				),
			},
			{
				ResourceName:      resourceVolumeV3Name,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"cascade",
				},
			},
		},
	})
}

func TestAccEvsStorageV3Volume_tags(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)
	t.Parallel()
	quotas.BookMany(t, volumeQuotas(12))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumeTags,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "tags.muh", "value-create"),
				),
			},
			{
				Config: testAccEvsStorageV3VolumeTagsUpdate,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "tags.muh", "value-update"),
				),
			},
		},
	})
}

func TestAccEvsStorageV3Volume_image(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)
	t.Parallel()
	quotas.BookMany(t, volumeQuotas(12))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumeImage,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "name", "volume_1"),
				),
			},
		},
	})
}

func TestAccEvsStorageV3Volume_timeout(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)
	t.Parallel()
	quotas.BookMany(t, volumeQuotas(12))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumeTimeout,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
				),
			},
		},
	})
}

func TestAccEvsStorageV3Volume_volumeType(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)
	t.Parallel()
	quotas.BookMany(t, volumeQuotas(12))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testAccEvsStorageV3VolumeVolumeType,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`volume type .+ doesn't exist`),
			},
		},
	})
}

func TestAccEvsStorageV3Volume_resize(t *testing.T) {
	var volume volumes.Volume

	rc := common.InitResourceCheck(
		resourceVolumeV3Name,
		&volume,
		getVolumeResourceFunc,
	)
	var volumeUpScaled volumes.Volume
	rcUpScaled := common.InitResourceCheck(resourceVolumeV3Name, &volumeUpScaled, getVolumeResourceFunc)
	t.Parallel()
	quotas.BookMany(t, volumeQuotas(20))

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumeBasic,
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "name", "volume_1"),
				),
			},
			{
				Config: testAccEvsStorageV3VolumeUpscale,
				Check: resource.ComposeTestCheckFunc(
					rcUpScaled.CheckResourceExists(),
					testAccCheckEvsStorageV3VolumePersists(resourceVolumeV3Name, &volumeUpScaled, &volume),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "size", "20"),
				),
			},
		},
	})
}

func testAccCheckEvsStorageV3VolumePersists(n string, volume, oldVolume *volumes.Volume) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if volume.ID != oldVolume.ID {
			return fmt.Errorf("volume %s was re-created", n)
		}
		return nil
	}
}

func TestAccEvsStorageV3Volume_performance(t *testing.T) {
	if os.Getenv("OS_EVS_GPSSD2_TEST") != "1" {
		t.Skip("OS_EVS_GPSSD2_TEST=1 enables billable GPSSD2 creation and replacement")
	}
	var original, replacement volumes.Volume
	rc := common.InitResourceCheck(resourceVolumeV3Name, &original, getVolumeResourceFunc)
	replacementRC := common.InitResourceCheck(resourceVolumeV3Name, &replacement, getVolumeResourceFunc)
	quotas.BookMany(t, volumeQuotas(12))
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccEvsStorageV3VolumePerformance(3000, 125),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "iops", "3000"),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "throughput", "125"),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "iops_info.0.total_val", "3000"),
				),
			},
			{Config: testAccEvsStorageV3VolumePerformance(3000, 125), PlanOnly: true, ExpectNonEmptyPlan: false},
			{
				Config: testAccEvsStorageV3VolumePerformance(3500, 150),
				Check: resource.ComposeTestCheckFunc(
					replacementRC.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "iops", "3500"),
					resource.TestCheckResourceAttr(resourceVolumeV3Name, "throughput", "150"),
					testAccEvsVolumePerformanceReplaced(&original, &replacement),
				),
			},
			{ResourceName: resourceVolumeV3Name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"cascade"}},
		},
	})
}

func testAccEvsVolumePerformanceReplaced(original, replacement *volumes.Volume) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if original.ID == replacement.ID {
			return fmt.Errorf("performance change did not replace EVS volume %s", original.ID)
		}
		return nil
	}
}

func testAccEvsStorageV3VolumePerformance(iops, throughput int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume-performance"
  availability_zone = "%s"
  volume_type       = "GPSSD2"
  size              = 12
  iops              = %d
  throughput        = %d
}
`, env.OS_AVAILABILITY_ZONE, iops, throughput)
}

var (
	testAccEvsStorageV3VolumeBasic = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1"
  description       = "first test volume"
  availability_zone = "%s"
  volume_type       = "SSD"
  size              = 12
}
`, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeUpdate = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1-updated"
  description       = "first test volume"
  availability_zone = "%s"
  volume_type       = "SSD"
  size              = 12
}
`, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeTags = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_tags"
  description       = "test volume with tags"
  availability_zone = "%s"
  volume_type       = "SSD"
  tags = {
    muh = "value-create"
    kuh = "value-create"
  }
  size = 12
}
`, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeTagsUpdate = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_tags-updated"
  description       = "test volume with tags"
  availability_zone = "%s"
  volume_type       = "SSD"
  tags = {
    muh = "value-update"
  }
  size = 12
}
`, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeImage = fmt.Sprintf(`
%s

resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1"
  availability_zone = "%s"
  volume_type       = "SSD"
  size              = 12
  image_id          = data.opentelekomcloud_images_image_v2.latest_image.id
}
`, common.DataSourceImage, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeTimeout = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1"
  description       = "first test volume"
  availability_zone = "%s"
  size              = 12
  volume_type       = "SSD"
  device_type       = "SCSI"
  timeouts {
    create = "10m"
    delete = "5m"
  }
}
`, env.OS_AVAILABILITY_ZONE)

	testAccEvsStorageV3VolumeVolumeType = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1"
  description       = "first test volume"
  availability_zone = "%s"
  volume_type       = "asfddasf"
  size              = 12
}
`, env.OS_AVAILABILITY_ZONE)
	testAccEvsStorageV3VolumeUpscale = fmt.Sprintf(`
resource "opentelekomcloud_evs_volume_v3" "volume_1" {
  name              = "volume_1"
  description       = "first test volume"
  availability_zone = "%s"
  volume_type       = "SSD"
  size              = 20
}
`, env.OS_AVAILABILITY_ZONE)
)
