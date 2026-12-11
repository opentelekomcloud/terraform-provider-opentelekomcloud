package acceptance

import (
	"fmt"
	"io"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/obs"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func TestAccObsBucket_basic(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketBasic(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bucket", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(resourceName, "bucket_domain_name", testAccObsBucketDomainName(rInt)),
					resource.TestCheckResourceAttr(resourceName, "acl", "private"),
					resource.TestCheckResourceAttr(resourceName, "storage_class", "STANDARD"),
					resource.TestCheckResourceAttr(resourceName, "region", env.OS_REGION_NAME),
				),
			},
			{
				Config: testAccObsBucketUpdate(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "acl", "public-read"),
					resource.TestCheckResourceAttr(resourceName, "storage_class", "WARM"),
				),
			},
			{
				Config: testAccObsBucketSSEDefaultKey(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.algorithm", "kms"),
				),
			},
			{
				Config: testAccObsBucketSSEObs(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.algorithm", "AES256"),
				),
			},
			{
				Config: testAccObsBucketSSE(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.kms_key_id", env.OS_KMS_ID),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.algorithm", "kms"),
				),
			},
			{
				Config:      testAccObsBucketSSEObsWithKey(rInt),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`kms_key_id` and `kms_project_id` can only be used with `algorithm = \"kms\"`"),
			},
			{
				Config: testAccObsBucketSSEObs(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.algorithm", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.0.kms_key_id", ""),
				),
			},
			{
				Config: testAccObsBucketUpdate(rInt),
				Check: resource.ComposeTestCheckFunc(testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "server_side_encryption.#", "0"),
				),
			},
		},
	})
}

func TestAccObsBucket_aclDrift(t *testing.T) {
	rInt := acctest.RandInt()
	rName := "opentelekomcloud_obs_bucket.bucket"
	bucketName := testAccObsBucketName(rInt)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketBasic(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					resource.TestCheckResourceAttr(rName, "acl", "private"),
					testAccCheckObsBucketACL(rName, obs.AclPrivate),
				),
			},
			{
				PreConfig: func() {
					testAccSetObsBucketACL(t, bucketName, obs.AclPublicRead)
				},
				Config: testAccObsBucketBasic(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					resource.TestCheckResourceAttr(rName, "acl", "private"),
					testAccCheckObsBucketACL(rName, obs.AclPrivate),
				),
			},
		},
	})
}

func TestAccObsBucket_tags(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithTags(rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "tags.name", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "bar"),
					resource.TestCheckResourceAttr(resourceName, "tags.key1", "value1"),
				),
			},
		},
	})
}

func TestAccObsBucket_versioning(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithVersioning(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "versioning", "true"),
				),
			},
			{
				Config: testAccObsBucketConfigWithDisableVersioning(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "versioning", "false"),
				),
			},
		},
	})
}

func TestAccObsBucket_logging(t *testing.T) {
	rInt := acctest.RandInt()
	targetBucket := fmt.Sprintf("tf-test-log-bucket-%d", rInt)
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithLogging(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					testAccCheckObsBucketLogging(resourceName, targetBucket, "log/"),
				),
			},
			{
				Config: testAccObsBucketConfigWithLoggingUpdated(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					testAccCheckObsBucketLogging(resourceName, targetBucket, "log/"),
					resource.TestCheckResourceAttr(resourceName, "logging.0.agency", "test"),
				),
			},
		},
	})
}

func TestAccObsBucket_lifecycle(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithLifecycle(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.0.name", "rule1"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.0.prefix", "path1/"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.name", "rule2"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.prefix", "path2/"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.2.name", "rule3"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.2.prefix", "path3/"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.transition.0.days", "30"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.transition.1.days", "180"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.2.noncurrent_version_transition.0.days", "60"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.2.noncurrent_version_transition.1.days", "180"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.2.abort_incomplete_multipart_upload.0.days", "360"),
				),
			},
		},
	})
}

func TestAccObsBucket_lifecycleFilter(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithLifecycleFilter(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.0.name", "rule1"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.0.prefix", "path1/"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.name", "rule2"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.prefix", "path2/"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.tag.0.key", "key1"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.tag.0.value", "value1"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.tag.1.key", "key2"),
					resource.TestCheckResourceAttr(resourceName, "lifecycle_rule.1.tag.1.value", "value2"),
				),
			},
		},
	})
}

func TestAccObsBucket_website(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketWebsiteConfigWithRoutingRules(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "website.0.index_document", "index.html"),
					resource.TestCheckResourceAttr(resourceName, "website.0.error_document", "error.html"),
				),
			},
		},
	})
}

func TestAccObsBucket_cors(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithCORS(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "cors_rule.0.allowed_origins.0", "https://www.example.com"),
					resource.TestCheckResourceAttr(resourceName, "cors_rule.0.allowed_methods.0", "PUT"),
					resource.TestCheckResourceAttr(resourceName, "cors_rule.0.allowed_headers.0", "*"),
					resource.TestCheckResourceAttr(resourceName, "cors_rule.0.expose_headers.1", "ETag"),
					resource.TestCheckResourceAttr(resourceName, "cors_rule.0.max_age_seconds", "3000"),
				),
			},
		},
	})
}

func TestAccObsBucket_notifications(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketConfigWithNotifications(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "event_notifications.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "event_notifications.0.events.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "event_notifications.0.filter_rule.#", "2"),
				),
			},
		},
	})
}

func TestAccObsBucket_pfs(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketPfs(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "parallel_fs", "true"),
					resource.TestCheckResourceAttr(resourceName, "bucket_version", "3.0"),
				),
			},
		},
	})
}

func TestAccObsBucket_WormPolicy(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketWormPolicyBasic(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "worm_policy.0.days", "15"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy"},
			},
			{
				Config:   testAccObsBucketWormPolicyBasic(rInt),
				PlanOnly: true,
			},
			{
				Config: testAccObsBucketWormPolicyUpdate(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "worm_policy.0.years", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy"},
			},
			{
				Config:   testAccObsBucketWormPolicyUpdate(rInt),
				PlanOnly: true,
			},
		},
	})
}

func TestAccObsBucket_UserDomainNames(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketUserDomainNamesBasic(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "user_domain_names.0", "www.test-check.com"),
				),
			},
			{
				Config: testAccObsBucketUserDomainNamesUpdate(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "user_domain_names.0", "www.test.com"),
				),
			},
		},
	})
}

func TestAccOBSBucket_VersioningObjectLockValidation(t *testing.T) {
	rInt := acctest.RandInt()
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccObsBucketWormPolicyValidation(rInt),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`OBS requires versioning to be enabled.+`),
			},
		},
	})
}

func TestAccObsBucket_enterpriseProject(t *testing.T) {
	if env.OS_ENTERPRISE_PROJECT_ID == "" || env.OS_ENTERPRISE_PROJECT_ID == "0" {
		t.Skip("OS_ENTERPRISE_PROJECT_ID must specify a non-default enterprise project")
	}

	rInt := acctest.RandInt()
	rName := "opentelekomcloud_obs_bucket.bucket"
	dataSourceName := "data.opentelekomcloud_obs_bucket.bucket"
	objectName := "opentelekomcloud_obs_bucket_object.object"
	var original obs.GetObjectMetadataOutput

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketObjectDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketEnterpriseProject(rInt, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					testAccCheckObsBucketObjectExists(objectName),
					testAccCheckObsBucketMigrationObject(objectName, &original),
					resource.TestCheckResourceAttr(rName, "id", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(rName, "enterprise_project_id", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "enterprise_project_id", "0"),
				),
			},
			{
				Config: testAccObsBucketEnterpriseProject(rInt, env.OS_ENTERPRISE_PROJECT_ID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					testAccCheckObsBucketObjectExists(objectName),
					testAccCheckObsBucketMigrationObject(objectName, &original),
					resource.TestCheckResourceAttr(rName, "id", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(rName, "enterprise_project_id", env.OS_ENTERPRISE_PROJECT_ID),
					resource.TestCheckResourceAttr(dataSourceName, "enterprise_project_id", env.OS_ENTERPRISE_PROJECT_ID),
				),
			},
			{
				ResourceName:            rName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy"},
			},
			{
				Config: testAccObsBucketEnterpriseProject(rInt, "0"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					testAccCheckObsBucketObjectExists(objectName),
					testAccCheckObsBucketMigrationObject(objectName, &original),
					resource.TestCheckResourceAttr(rName, "id", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(rName, "enterprise_project_id", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "enterprise_project_id", "0"),
				),
			},
			{
				Config: testAccObsBucketEnterpriseProject(rInt, env.OS_ENTERPRISE_PROJECT_ID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(rName),
					testAccCheckObsBucketObjectExists(objectName),
					testAccCheckObsBucketMigrationObject(objectName, &original),
					resource.TestCheckResourceAttr(rName, "id", testAccObsBucketName(rInt)),
					resource.TestCheckResourceAttr(rName, "enterprise_project_id", env.OS_ENTERPRISE_PROJECT_ID),
					resource.TestCheckResourceAttr(dataSourceName, "enterprise_project_id", env.OS_ENTERPRISE_PROJECT_ID),
				),
			},
		},
	})
}

func testAccCheckObsBucketMigrationObject(n string, original *obs.GetObjectMetadataOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("OBS object %s missing from state", n)
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OBS client: %w", err)
		}

		output, err := client.GetObject(&obs.GetObjectInput{
			GetObjectMetadataInput: obs.GetObjectMetadataInput{
				Bucket: rs.Primary.Attributes["bucket"],
				Key:    rs.Primary.ID,
			},
		})
		if err != nil {
			return fmt.Errorf("error reading object during migration check: %w", err)
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {
				return
			}
		}(output.Body)

		body, err := io.ReadAll(output.Body)
		if err != nil {
			return fmt.Errorf("error reading OBS object content: %w", err)
		}
		if string(body) != rs.Primary.Attributes["content"] {
			return fmt.Errorf("object content changed during enterprise project migration")
		}
		if original.ETag == "" {
			*original = output.GetObjectMetadataOutput
		} else if output.ETag != original.ETag || !output.LastModified.Equal(original.LastModified) {
			return fmt.Errorf("object was modified during enterprise project migration")
		}
		if rs.Primary.ID != "migration-test.txt" {
			return fmt.Errorf("object ID changed: got %q, want migration-test.txt", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckObsBucketDestroy(s *terraform.State) error {
	config := common.TestAccProvider.Meta().(*cfg.Config)
	client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
	if err != nil {
		return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opentelekomcloud_obs_bucket" {
			continue
		}

		_, err := client.HeadBucket(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("bucket %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckObsBucketExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set")
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
		}

		_, err = client.HeadBucket(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("bucket not found: %v", err)
		}
		return nil
	}
}

func testAccCheckObsBucketLogging(name, target, prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("not found: %s", name)
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
		}

		output, err := client.GetBucketLoggingConfiguration(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error getting logging configuration of OBS bucket: %s", err)
		}

		if output.TargetBucket != target {
			return fmt.Errorf("%s.logging: Attribute 'target_bucket' expected %s, got %s",
				name, output.TargetBucket, target)
		}
		if output.TargetPrefix != prefix {
			return fmt.Errorf("%s.logging: Attribute 'target_prefix' expected %s, got %s",
				name, output.TargetPrefix, prefix)
		}

		return nil
	}
}

func testAccCheckObsBucketACL(name string, expected obs.AclType) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("not found: %s", name)
		}

		config := common.TestAccProvider.Meta().(*cfg.Config)
		client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("error creating OpenTelekomCloud OBS client: %s", err)
		}

		output, err := client.GetBucketAcl(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error getting acl configuration of OBS bucket: %s", err)
		}

		actual, ok := flattenTestAccObsBucketACL(output)
		if !ok {
			return fmt.Errorf("bucket %s acl does not match a supported canned acl: owner=%q grants=%s",
				rs.Primary.ID, output.Owner.ID, formatTestAccObsBucketGrants(output.Grants))
		}
		if actual != expected {
			return fmt.Errorf("%s.acl: expected %s, got %s (owner=%q grants=%s)",
				name, expected, actual, output.Owner.ID, formatTestAccObsBucketGrants(output.Grants))
		}

		return nil
	}
}

func testAccSetObsBucketACL(t *testing.T, bucketName string, acl obs.AclType) {
	t.Helper()

	config := common.TestAccProvider.Meta().(*cfg.Config)
	client, err := config.NewObjectStorageClient(env.OS_REGION_NAME)
	if err != nil {
		t.Fatalf("error creating OpenTelekomCloud OBS client: %s", err)
	}

	_, err = client.SetBucketAcl(&obs.SetBucketAclInput{
		Bucket: bucketName,
		ACL:    acl,
	})
	if err != nil {
		t.Fatalf("error updating acl of OBS bucket: %s", err)
	}
}

func flattenTestAccObsBucketACL(output *obs.GetBucketAclOutput) (obs.AclType, bool) {
	if output == nil || output.Owner.ID == "" {
		return "", false
	}

	ownerID := output.Owner.ID
	has := func(granteeType obs.GranteeType, granteeID string, granteeURI obs.GroupUriType, permission obs.PermissionType) bool {
		for _, grant := range output.Grants {
			actualURI := grant.Grantee.URI
			if grant.Grantee.Type == obs.GranteeUser {
				actualURI = ""
			}
			if grant.Grantee.Type == granteeType &&
				grant.Grantee.ID == granteeID &&
				actualURI == granteeURI &&
				grant.Permission == permission {
				return true
			}
		}
		return false
	}

	switch {
	case len(output.Grants) == 1 &&
		has(obs.GranteeUser, ownerID, "", obs.PermissionFullControl):
		return obs.AclPrivate, true
	case len(output.Grants) == 2 &&
		has(obs.GranteeUser, ownerID, "", obs.PermissionFullControl) &&
		has(obs.GranteeGroup, "", obs.GroupAllUsers, obs.PermissionRead):
		return obs.AclPublicRead, true
	case len(output.Grants) == 3 &&
		has(obs.GranteeUser, ownerID, "", obs.PermissionFullControl) &&
		has(obs.GranteeGroup, "", obs.GroupAllUsers, obs.PermissionRead) &&
		has(obs.GranteeGroup, "", obs.GroupAllUsers, obs.PermissionWrite):
		return obs.AclPublicReadWrite, true
	case len(output.Grants) == 3 &&
		has(obs.GranteeUser, ownerID, "", obs.PermissionFullControl) &&
		has(obs.GranteeGroup, "", obs.GroupLogDelivery, obs.PermissionWrite) &&
		has(obs.GranteeGroup, "", obs.GroupLogDelivery, obs.PermissionReadAcp):
		return obs.AclLogDeliveryWrite, true
	default:
		return "", false
	}
}

func formatTestAccObsBucketGrants(grants []obs.Grant) string {
	if len(grants) == 0 {
		return "[]"
	}

	out := "["
	for i, grant := range grants {
		if i > 0 {
			out += ", "
		}
		out += fmt.Sprintf("{type=%q id=%q uri=%q permission=%q delivered=%t}",
			grant.Grantee.Type,
			grant.Grantee.ID,
			grant.Grantee.URI,
			grant.Permission,
			grant.Delivered,
		)
	}
	out += "]"
	return out
}

// These need a bit of randomness as the name can only be used once globally
func testAccObsBucketName(randInt int) string {
	return fmt.Sprintf("tf-test-bucket-%d", randInt)
}

func testAccObsBucketDomainName(randInt int) string {
	return fmt.Sprintf("tf-test-bucket-%d.obs.%s.otc.t-systems.com", randInt, env.OS_REGION_NAME)
}

func testAccObsBucketBasic(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "STANDARD"
  acl           = "private"
}
`, randInt)
}

func testAccObsBucketUpdate(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "WARM"
  acl           = "public-read"
  versioning    = true
}
`, randInt)
}

func testAccObsBucketSSEDefaultKey(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "WARM"
  acl           = "public-read"
  force_destroy = true
  server_side_encryption {
    algorithm = "kms"
  }
}
`, randInt)
}

func testAccObsBucketSSE(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "WARM"
  acl           = "public-read"
  force_destroy = true
  server_side_encryption {
    algorithm  = "kms"
    kms_key_id = "%s"
  }
}
`, randInt, env.OS_KMS_ID)
}

func testAccObsBucketSSEObs(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "WARM"
  acl           = "public-read"
  force_destroy = true
  server_side_encryption {
    algorithm = "AES256"
  }
}
`, randInt)
}

func testAccObsBucketSSEObsWithKey(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "WARM"
  acl           = "public-read"
  force_destroy = true
  server_side_encryption {
    algorithm  = "AES256"
    kms_key_id = "any-key-id"
  }
}
`, randInt)
}

func testAccObsBucketConfigWithTags(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  acl    = "private"

  tags = {
    name = "tf-test-bucket-%d"
    foo  = "bar"
    key1 = "value1"
  }
}
`, randInt, randInt)
}

func testAccObsBucketConfigWithVersioning(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  acl        = "private"
  versioning = true
}
`, randInt)
}

func testAccObsBucketConfigWithDisableVersioning(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  acl        = "private"
  versioning = false
}
`, randInt)
}

func testAccObsBucketConfigWithLogging(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "log_bucket" {
  bucket        = "tf-test-log-bucket-%d"
  acl           = "log-delivery-write"
  force_destroy = "true"
}
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  acl    = "private"

  logging {
    target_bucket = opentelekomcloud_obs_bucket.log_bucket.id
    target_prefix = "log/"
  }
}
`, randInt, randInt)
}

func testAccObsBucketConfigWithLoggingUpdated(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_identity_agency_v3" "agency_1" {
  name                  = "test"
  delegated_domain_name = "op_svc_obs"
  domain_roles          = ["OBS Administrator"]
}

resource "opentelekomcloud_obs_bucket" "log_bucket" {
  bucket        = "tf-test-log-bucket-%d"
  acl           = "log-delivery-write"
  force_destroy = "true"
}
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  acl    = "private"

  logging {
    target_bucket = opentelekomcloud_obs_bucket.log_bucket.id
    target_prefix = "log/"
    agency        = opentelekomcloud_identity_agency_v3.agency_1.name
  }
}
`, randInt, randInt)
}

func testAccObsBucketConfigWithLifecycle(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  acl        = "private"
  versioning = true

  lifecycle_rule {
    name    = "rule1"
    prefix  = "path1/"
    enabled = true

    expiration {
      days = 365
    }
  }
  lifecycle_rule {
    name    = "rule2"
    prefix  = "path2/"
    enabled = true

    expiration {
      days = 365
    }

    transition {
      days          = 30
      storage_class = "WARM"
    }
    transition {
      days          = 180
      storage_class = "COLD"
    }
  }
  lifecycle_rule {
    name    = "rule3"
    prefix  = "path3/"
    enabled = true

    noncurrent_version_expiration {
      days = 365
    }

    noncurrent_version_transition {
      days          = 60
      storage_class = "WARM"
    }
    noncurrent_version_transition {
      days          = 180
      storage_class = "COLD"
    }
    abort_incomplete_multipart_upload {
      days = 360
    }
  }
}
`, randInt)
}

func testAccObsBucketConfigWithLifecycleFilter(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  acl        = "private"
  versioning = true

  lifecycle_rule {
    name    = "rule1"
    prefix  = "path1/"
    enabled = true

    expiration {
      days = 365
    }
  }
  lifecycle_rule {
    name    = "rule2"
    prefix  = "path2/"
    enabled = true
    tag {
      key   = "key1"
      value = "value1"
    }
    tag {
      key   = "key2"
      value = "value2"
    }
    noncurrent_version_expiration {
      days = 365
    }

    noncurrent_version_transition {
      days          = 60
      storage_class = "WARM"
    }
  }
}
`, randInt)
}

func testAccObsBucketWebsiteConfigWithRoutingRules(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  acl    = "public-read"

  website {
    index_document = "index.html"
    error_document = "error.html"
    routing_rules  = <<EOF
[{
	"Condition": {
		"KeyPrefixEquals": "docs/"
	},
	"Redirect": {
		"ReplaceKeyPrefixWith": "documents/"
	}
}]
EOF
  }
}
`, randInt)
}

func testAccObsBucketConfigWithCORS(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  acl    = "public-read"

  cors_rule {
    allowed_headers = ["*"]
    allowed_methods = ["PUT", "POST"]
    allowed_origins = ["https://www.example.com"]
    expose_headers  = ["x-amz-server-side-encryption", "ETag"]
    max_age_seconds = 3000
  }
}
`, randInt)
}

func testAccObsBucketConfigWithNotifications(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_smn_topic_v2" "topic" {
  name         = "obs-notifications"
  display_name = "The display name of topic_1"
}

resource "opentelekomcloud_smn_topic_attribute_v2" "policy" {
  topic_urn       = opentelekomcloud_smn_topic_v2.topic.id
  attribute_name  = "access_policy"
  topic_attribute = <<EOF
{
  "Version": "2016-09-07",
  "Id": "__default_policy_ID",
  "Statement": [
    {
      "Sid": "__service_pub_0",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "obs",
          "s3"
        ]
      },
      "Action": [
        "SMN:Publish",
        "SMN:QueryTopicDetail"
      ],
      "Resource": "${opentelekomcloud_smn_topic_v2.topic.id}"
    }
  ]
}
EOF

  depends_on = [opentelekomcloud_smn_topic_v2.topic]
}

resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%[1]d"
  acl    = "private"

  event_notifications {
    topic = opentelekomcloud_smn_topic_v2.topic.id
    events = [
      "ObjectCreated:*",
      "ObjectRemoved:*",
    ]
    filter_rule {
      name  = "prefix"
      value = "smn"
    }
    filter_rule {
      name  = "suffix"
      value = ".jpg"
    }
  }

  depends_on = [opentelekomcloud_smn_topic_attribute_v2.policy]
}
`, randInt)
}

func testAccObsBucketPfs(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket      = "tf-test-bucket-%d"
  parallel_fs = true
}
`, randInt)
}

func testAccObsBucketWormPolicyBasic(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  versioning = true
  worm_policy {
    days = 15
  }
}
`, randInt)
}

func testAccObsBucketWormPolicyUpdate(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket     = "tf-test-bucket-%d"
  versioning = true
  worm_policy {
    years = 1
  }
}
`, randInt)
}

func testAccObsBucketWormPolicyValidation(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  worm_policy {
    years = 1
  }
}
`, randInt)
}

func testAccObsBucketUserDomainNamesBasic(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  user_domain_names = [
    "www.test-check.com",
    "www.test.com",
    "www.tf.com"
  ]
}
`, randInt)
}

func TestAccObsBucket_dotBucketName(t *testing.T) {
	rInt := acctest.RandInt()
	resourceName := "opentelekomcloud_obs_bucket.bucket"
	bucketName := testAccObsBucketDotBucketName(rInt)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckObsBucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccObsBucketDotName(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bucket", bucketName),
					resource.TestCheckResourceAttr(resourceName, "acl", "private"),
					resource.TestCheckResourceAttr(resourceName, "storage_class", "STANDARD"),
				),
			},
			{
				Config: testAccObsBucketDotNameUpdate(rInt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckObsBucketExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bucket", bucketName),
					resource.TestCheckResourceAttr(resourceName, "acl", "public-read"),
					resource.TestCheckResourceAttr(resourceName, "storage_class", "WARM"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"force_destroy",
				},
			},
		},
	})
}

func testAccObsBucketDotBucketName(randInt int) string {
	return fmt.Sprintf("tf-test.bucket.%d", randInt)
}

func testAccObsBucketDotName(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test.bucket.%d"
  storage_class = "STANDARD"
  acl           = "private"
  force_destroy = true
}
`, randInt)
}

func testAccObsBucketDotNameUpdate(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test.bucket.%d"
  storage_class = "WARM"
  acl           = "public-read"
  force_destroy = true
  versioning    = true
}
`, randInt)
}

func testAccObsBucketUserDomainNamesUpdate(randInt int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket = "tf-test-bucket-%d"
  user_domain_names = [
    "www.test.com"
  ]
}
`, randInt)
}

func testAccObsBucketEnterpriseProject(randInt int, projectID string) string {
	assignment := ""
	if projectID != "" {
		assignment = fmt.Sprintf("enterprise_project_id = %q", projectID)
	}
	return fmt.Sprintf(`
provider "opentelekomcloud" {
  enterprise_project_id = "0"
}

resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-test-bucket-%d"
  storage_class = "STANDARD"
  acl           = "private"
  %s
}

resource "opentelekomcloud_obs_bucket_object" "object" {
  bucket  = opentelekomcloud_obs_bucket.bucket.bucket
  key     = "migration-test.txt"
  content = "object content preserved during enterprise project migration"
}

data "opentelekomcloud_obs_bucket" "bucket" {
  bucket = opentelekomcloud_obs_bucket.bucket.bucket
}
`, randInt, assignment)
}
