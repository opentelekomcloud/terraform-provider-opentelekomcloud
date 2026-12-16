package acceptance

import (
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/obs"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"

	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	obss "github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/services/obs"
)

func TestAccObsBucketObject_source(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "tf-acc-obs-obj-source")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		th.AssertNoErr(t, os.Remove(tmpFile.Name()))
	})

	rInt := acctest.RandInt()
	// write some data to the tempfile
	err = ioutil.WriteFile(tmpFile.Name(), []byte("initial object state"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketObject_configSource(rInt, tmpFile.Name()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketObjectExists("opentelekomcloud_obs_bucket_object.object"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "key", "test-key"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "content_type", "binary/octet-stream"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "storage_class", "STANDARD"),
					testAccCheckObsBucketObjectSse("opentelekomcloud_obs_bucket_object.object", ""),
				),
			},
			{
				// update with encryption
				Config: testAccObsBucketObject_configWithSSE(rInt, tmpFile.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "encryption", "true"),
					testAccCheckObsBucketObjectSse("opentelekomcloud_obs_bucket_object.object", "kms"),
				),
			},
			{
				Config: testAccObsBucketObject_configWithSSEObs(rInt, tmpFile.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "sse_algorithm", "AES256"),
					testAccCheckObsBucketObjectSse("opentelekomcloud_obs_bucket_object.object", "AES256"),
				),
			},
			{
				Config: testAccObsBucketObject_configSource(rInt, tmpFile.Name()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketObjectSse("opentelekomcloud_obs_bucket_object.object", ""),
				),
			},
		},
	})
}

func TestAccObsBucketObject_bucketEncryption(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket_object.object"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "AES256", ""),
				Check:  testAccCheckObsBucketObjectSse(resourceName, "AES256"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "AES256", "encryption = true"),
				Check:  testAccCheckObsBucketObjectSse(resourceName, "kms"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "AES256", ""),
				Check:  testAccCheckObsBucketObjectSse(resourceName, "AES256"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "kms", ""),
				Check:  testAccCheckObsBucketObjectSse(resourceName, "AES256"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "", `content_type = "text/plain"`),
				Check:  testAccCheckObsBucketObjectSse(resourceName, ""),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "kms", ""),
				Check:  testAccCheckObsBucketObjectSse(resourceName, "kms"),
			},
		},
	})
}

func TestAccObsBucketObject_encryptionValidation(t *testing.T) {
	rInt := acctest.RandInt()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccObsBucketObject_configBucketSSE(rInt, "AES256", `sse_algorithm = "AES256"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`sse_algorithm` can only be used with `encryption = true`"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "AES256", `
  encryption    = true
  sse_algorithm = "AES256"
  kms_key_id    = "any-key-id"
`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`kms_key_id` can only be used with `sse_algorithm = \"kms\"`"),
			},
			{
				Config: testAccObsBucketObject_configBucketSSE(rInt, "AES256", `
  encryption    = opentelekomcloud_obs_bucket.object_bucket.bucket_domain_name != ""
  sse_algorithm = "kms"
`),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccObsBucketObject_content(t *testing.T) {
	rInt := acctest.RandInt()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {},
				Config:    testAccObsBucketObject_configContent(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketObjectExists("opentelekomcloud_obs_bucket_object.object"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "key", "test-key"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "size", "19"),
				),
			},
		},
	})
}

func TestAccObsBucketObject_emptyContent(t *testing.T) {
	rInt := acctest.RandInt()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketObject_configEmptyContent(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketObjectExists("opentelekomcloud_obs_bucket_object.object"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "key", "test-key"),
					resource.TestCheckResourceAttr(
						"opentelekomcloud_obs_bucket_object.object", "size", "0"),
				),
			},
		},
	})
}

func TestAccObsBucketObject_withVersionedContent(t *testing.T) {
	rInt := acctest.RandInt()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {},
				Config:    testAccObsBucketObject_configWithContent(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketObjectExists("opentelekomcloud_obs_bucket_object.object"),
				),
			},
		},
	})
}

func TestAccObsBucketObject_nothing(t *testing.T) {
	rInt := acctest.RandInt()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				PreConfig:   func() {},
				Config:      testAccObsBucketObject_configNothing(rInt),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("one of `content,source` must be specified"),
			},
		},
	})
}

func testAccCheckObsBucketObjectDestroy(s *terraform.State) error {
	config := common.TestAccProvider.Meta().(*cfg.Config)
	obsClient, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
	if err != nil {
		return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opentelekomcloud_obs_bucket_object" {
			continue
		}

		bucket := rs.Primary.Attributes["bucket"]
		key := rs.Primary.Attributes["key"]
		input := &obs.ListObjectsInput{}
		input.Bucket = bucket
		input.Prefix = key

		resp, err := obsClient.ListObjects(input)
		if err != nil {
			if obsError, ok := err.(obs.ObsError); ok && obsError.Code == "NoSuchBucket" {
				return nil
			}
			return fmt.Errorf("error listing objects of OBS bucket %s: %s", bucket, err)
		}

		var exist bool
		for _, content := range resp.Contents {
			if key == content.Key {
				exist = true
				break
			}
		}
		if exist {
			return fmt.Errorf("resource %s still exists in bucket %s", rs.Primary.ID, bucket)
		}
	}

	return nil
}

func testAccCheckObsBucketObjectExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not Found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no OBS Bucket Object ID is set")
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		obsClient, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
		}

		bucket := rs.Primary.Attributes["bucket"]
		key := rs.Primary.Attributes["key"]
		input := &obs.ListObjectsInput{}
		input.Bucket = bucket
		input.Prefix = key

		resp, err := obsClient.ListObjects(input)
		if err != nil {
			return obss.GetObsError("error listing objects of OBS bucket", bucket, err)
		}

		var exist bool
		for _, content := range resp.Contents {
			if key == content.Key {
				exist = true
				break
			}
		}
		if !exist {
			return fmt.Errorf("resource %s not found in bucket %s", rs.Primary.ID, bucket)
		}

		return nil
	}
}

// testAccCheckObsBucketObjectSse checks the server-side encryption OBS reports for the object: kms, AES256 or none
func testAccCheckObsBucketObjectSse(n, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not Found: %s", n)
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		obsClient, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
		}

		meta, err := obsClient.GetObjectMetadata(&obs.GetObjectMetadataInput{
			Bucket: rs.Primary.Attributes["bucket"],
			Key:    rs.Primary.Attributes["key"],
		})
		if err != nil {
			return fmt.Errorf("error getting metadata of OBS object %s: %s", rs.Primary.ID, err)
		}

		got := ""
		if meta.SseHeader != nil {
			got = meta.SseHeader.GetEncryption()
		}
		if got != want {
			return fmt.Errorf("expected server-side encryption %q of OBS object %s, got %q", want, rs.Primary.ID, got)
		}
		return nil
	}
}

func testAccObsBucketObject_configNothing(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}
resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket = opentelekomcloud_obs_bucket.object_bucket.bucket
  key    = "test-key"
}
`, randInt)
}

func testAccObsBucketObject_configSource(randInt int, source string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}
resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket       = opentelekomcloud_obs_bucket.object_bucket.bucket
  key          = "test-key"
  source       = "%s"
  content_type = "binary/octet-stream"
}
`, randInt, source)
}

func testAccObsBucketObject_configContent(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}
resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket  = opentelekomcloud_obs_bucket.object_bucket.bucket
  key     = "test-key"
  content = "some_bucket_content"
}
`, randInt)
}

func testAccObsBucketObject_configEmptyContent(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}
resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket  = opentelekomcloud_obs_bucket.object_bucket.bucket
  key     = "test-key"
  content = ""
}
`, randInt)
}

func testAccObsBucketObject_configWithSSE(randInt int, source string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}

resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket       = opentelekomcloud_obs_bucket.object_bucket.bucket
  key          = "test-key"
  source       = "%s"
  content_type = "binary/octet-stream"
  encryption   = true
  kms_key_id   = "%s"
}
`, randInt, source, os.Getenv("OS_KMS_ID"))
}

func testAccObsBucketObject_configWithSSEObs(randInt int, source string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
}

resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket        = opentelekomcloud_obs_bucket.object_bucket.bucket
  key           = "test-key"
  source        = "%s"
  content_type  = "binary/octet-stream"
  encryption    = true
  sse_algorithm = "AES256"
}
`, randInt, source)
}

func testAccObsBucketObject_configBucketSSE(randInt int, bucketAlgorithm, objectEncryption string) string {
	bucketEncryption := ""
	if bucketAlgorithm != "" {
		bucketEncryption = fmt.Sprintf(`server_side_encryption {
    algorithm = "%s"
  }`, bucketAlgorithm)
	}
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket = "tf-object-test-bucket-%d"
  %s
}

resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket  = opentelekomcloud_obs_bucket.object_bucket.bucket
  key     = "test-key"
  content = "some_bucket_content"
  %s
}
`, randInt, bucketEncryption, objectEncryption)
}

func testAccObsBucketObject_configWithContent(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "object_bucket" {
  bucket     = "tf-object-test-bucket-%d"
  versioning = true
}

resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket       = opentelekomcloud_obs_bucket.object_bucket.bucket
  key          = "tf-testing-obj-1-all-params"
  content      = <<CONTENT
{"msg": "Hi there!"}
CONTENT
  content_type = "application/unknown"
}
`, randInt)
}
