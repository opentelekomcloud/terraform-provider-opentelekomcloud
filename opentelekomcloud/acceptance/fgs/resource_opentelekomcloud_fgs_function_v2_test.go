package fgs

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/fgs/v2/function"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func getResourceObj(conf *cfg.Config, state *terraform.ResourceState) (interface{}, error) {
	c, err := conf.FuncGraphV2Client(env.OS_REGION_NAME)
	if err != nil {
		return nil, fmt.Errorf("error creating OpenTelekomCloud FunctionGraph client: %s", err)
	}
	return function.GetMetadata(c, state.Primary.ID)
}

func TestAccFgsV2Function_basic(t *testing.T) {
	var (
		f               function.FuncGraph
		randName        = fmt.Sprintf("fgs-acc-api%s", acctest.RandString(5))
		obsObjectConfig = zipFileUploadResourcesConfig()
		resourceName    = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_basic_step1(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestMatchResourceAttr(resourceName, "functiongraph_version", regexp.MustCompile(`v1|v2`)),
					resource.TestCheckResourceAttr(resourceName, "description", "function test"),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "bar"),
					resource.TestCheckResourceAttr(resourceName, "tags.key", "value"),
					resource.TestCheckResourceAttrSet(resourceName, "urn"),
					resource.TestCheckResourceAttrSet(resourceName, "version"),
					resource.TestCheckResourceAttr(resourceName, "code_type", "inline"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.0.trigger_access_vpcs.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.0.disable_public_network", "true"),
				),
			},
			{
				Config: testAccFgsV2Function_basic_step2(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "description", "function test update"),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "baar"),
					resource.TestCheckResourceAttr(resourceName, "tags.newkey", "value"),
					resource.TestCheckResourceAttrSet(resourceName, "urn"),
					resource.TestCheckResourceAttrSet(resourceName, "version"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.0.trigger_access_vpcs.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.0.disable_public_network", "false"),
				),
			},
			{
				Config: testAccFgsV2Function_basic_step3(randName, obsObjectConfig),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "code_type", "obs"),
					resource.TestCheckResourceAttr(resourceName, "network_controller.0.trigger_access_vpcs.#", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
					"agency",
					"source_code_hash",
					"tags",
				},
			},
		},
	})
}

func TestAccFgsV2Function_text(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_text(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
				},
			},
		},
	})
}

func TestAccFgsV2Function_dependList(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_dependList(randName, "function dependency test", "opentelekomcloud_fgs_dependency_version_v2.test.version_id"),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "description", "function dependency test"),
					resource.TestCheckResourceAttr(resourceName, "depend_list.#", "1"),
				),
			},
			{
				Config: testAccFgsV2Function_dependList(randName, "function dependency test update", "opentelekomcloud_fgs_dependency_version_v2.test.version_id"),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "description", "function dependency test update"),
					resource.TestCheckResourceAttr(resourceName, "depend_list.#", "1"),
				),
			},
			{
				Config: testAccFgsV2Function_dependList(randName, "function dependency test update", ""),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "description", "function dependency test update"),
					resource.TestCheckResourceAttr(resourceName, "depend_list.#", "0"),
				),
			},
		},
	})
}

func TestAccFgsV2Function_enableAuthInHeader(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_enableAuthInHeader(randName, true),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "enable_auth_in_header", "true"),
				),
			},
			{
				Config: testAccFgsV2Function_enableAuthInHeader(randName, false),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "enable_auth_in_header", "false"),
				),
			},
		},
	})
}

func TestAccFgsV2Function_createByImage(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	rName1 := "opentelekomcloud_fgs_function_v2.create_with_vpc_access"
	rName2 := "opentelekomcloud_fgs_function_v2.create_without_vpc_access"

	rc1 := common.InitResourceCheck(
		rName1,
		&f,
		getResourceObj,
	)

	rc2 := common.InitResourceCheck(
		rName2,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			common.TestAccPreCheck(t)
			common.TestAccPreCheckComponentDeployment(t)
			common.TestAccPreCheckImageUrlUpdated(t)
		},
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc1.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_createByImage_step_1(randName),
				Check: resource.ComposeTestCheckFunc(
					rc1.CheckResourceExists(),
					resource.TestCheckResourceAttr(rName1, "name", randName+"_1"),
					resource.TestCheckResourceAttr(rName1, "agency", "fg_agency"),
					resource.TestCheckResourceAttr(rName1, "runtime", "Custom Image"),
					resource.TestCheckResourceAttr(rName1, "handler", "-"),
					resource.TestCheckResourceAttr(rName1, "custom_image.0.url", common.OTC_BUILD_IMAGE_URL),
					resource.TestCheckResourceAttrSet(rName1, "vpc_id"),
					resource.TestCheckResourceAttrSet(rName1, "network_id"),
					resource.TestCheckResourceAttrSet(rName1, "peering_cidr"),
					rc2.CheckResourceExists(),
					resource.TestCheckResourceAttr(rName2, "name", randName+"_2"),
					resource.TestCheckResourceAttr(rName2, "agency", "fg_agency"),
					resource.TestCheckResourceAttr(rName2, "runtime", "Custom Image"),
					resource.TestCheckResourceAttr(rName2, "handler", "-"),
					resource.TestCheckResourceAttr(rName2, "custom_image.0.url", common.OTC_BUILD_IMAGE_URL),
					resource.TestCheckResourceAttr(rName2, "vpc_id", ""),
					resource.TestCheckResourceAttr(rName2, "network_id", ""),
				),
			},
			{
				Config: testAccFgsV2Function_createByImage_step_2(randName),
				Check: resource.ComposeTestCheckFunc(
					rc1.CheckResourceExists(),
					resource.TestCheckResourceAttr(rName1, "handler", "-"),
					resource.TestCheckResourceAttr(rName1, "vpc_id", ""),
					resource.TestCheckResourceAttr(rName1, "network_id", ""),
					resource.TestCheckResourceAttr(rName1, "custom_image.0.url", common.OTC_BUILD_IMAGE_URL_UPDATED),
					rc2.CheckResourceExists(),
					resource.TestCheckResourceAttr(rName2, "handler", "-"),
					resource.TestCheckResourceAttr(rName2, "custom_image.0.url", common.OTC_BUILD_IMAGE_URL_UPDATED),
					resource.TestCheckResourceAttrSet(rName2, "vpc_id"),
					resource.TestCheckResourceAttrSet(rName2, "network_id"),
					resource.TestCheckResourceAttrSet(rName2, "peering_cidr"),
				),
			},
			{
				ResourceName:      rName1,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"xrole",
					"agency",
				},
			},
			{
				ResourceName:      rName2,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"xrole",
					"agency",
				},
			},
		},
	})
}

func TestAccFgsV2Function_logConfig(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_logConfig(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "functiongraph_version", "v2"),
					resource.TestCheckResourceAttrSet(resourceName, "log_group_id"),
					resource.TestCheckResourceAttrSet(resourceName, "log_topic_id"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.tag1", "Tag1"),
				),
			},
			{
				Config: testAccFgsV2Function_logConfigUpdate(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "functiongraph_version", "v2"),
					resource.TestCheckResourceAttrSet(resourceName, "log_group_id"),
					resource.TestCheckResourceAttrSet(resourceName, "log_topic_id"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.tag1", "Tag1"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.tag2", "Tag2"),
				),
			},
			{
				Config: testAccFgsV2Function_logConfigTagUpdate(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.tag1", "Tag1"),
					resource.TestCheckResourceAttr(resourceName, "lts_custom_tag.tag2", "Tag2-updated"),
				),
			},
		},
	})
}

func zipFileUploadResourcesConfig() string {
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))

	return fmt.Sprintf(`
variable "script_content" {
  type    = string
  default = <<EOT
def main():
    print("Hello, World!")

if __name__ == "__main__":
    main()
EOT
}

resource "opentelekomcloud_obs_bucket" "test" {
  bucket = "%[1]s"
  acl    = "private"

  provisioner "local-exec" {
    command = "echo '${var.script_content}' >> test.py\nzip -r test.zip test.py"
  }
  provisioner "local-exec" {
    command = "rm test.zip test.py"
    when    = destroy
  }
}

resource "opentelekomcloud_obs_bucket_object" "test" {
  bucket = opentelekomcloud_obs_bucket.test.bucket
  key    = "test.zip"
  source = abspath("./test.zip")
}`, randName)
}

func testAccFgsV2Function_basic_step1(rName string) string {
	//nolint:revive
	return fmt.Sprintf(`

resource "opentelekomcloud_vpc_v1" "trigger_access_1" {
  name = "%[1]s-trigger-1"
  cidr = "192.168.0.0/16"
}

resource "opentelekomcloud_vpc_v1" "trigger_access_2" {
  name = "%[1]s-trigger-2"
  cidr = "192.168.0.0/16"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  description = "function test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"
  func_code   = "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIgKGV2ZW50LCBjb250ZXh0KToKICAgIG91dHB1dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIHJldHVybiBvdXRwdXQ="

  encrypted_user_data = jsonencode({
    "ENCRYPTED" : "secret",
  })

  network_controller {
    disable_public_network = true

    trigger_access_vpcs {
      vpc_id = opentelekomcloud_vpc_v1.trigger_access_1.id
    }

    trigger_access_vpcs {
      vpc_id = opentelekomcloud_vpc_v1.trigger_access_2.id
    }
  }

  tags = {
    foo = "bar"
    key = "value"
  }
}
`, rName)
}

func testAccFgsV2Function_basic_step2(rName string) string {
	return fmt.Sprintf(`
%[1]s

resource "opentelekomcloud_vpc_v1" "trigger_access_1" {
  name = "%[2]s-trigger-1"
  cidr = "192.168.0.0/16"
}

resource "opentelekomcloud_vpc_v1" "trigger_access_2" {
  name = "%[2]s-trigger-2"
  cidr = "192.168.0.0/16"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[2]s"
  app         = "default"
  description = "function test update"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"
  func_code   = "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIgKGV2ZW50LCBjb250ZXh0KToKICAgIG91dHB1dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIHJldHVybiBvdXRwdXQ="
  agency      = "fg_agency"
  vpc_id      = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.vpc_id
  network_id  = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.network_id

  encrypted_user_data = jsonencode({
    "ENCRYPTED" : "secret-update",
  })

  network_controller {
    disable_public_network = false

    trigger_access_vpcs {
      vpc_id = opentelekomcloud_vpc_v1.trigger_access_1.id
    }

    trigger_access_vpcs {
      vpc_id = opentelekomcloud_vpc_v1.trigger_access_2.id
    }
  }

  tags = {
    foo    = "baar"
    newkey = "value"
  }
}
`, common.DataSourceSubnet, rName)
}

func testAccFgsV2Function_basic_step3(rName, obsConfig string) string {
	return fmt.Sprintf(`
%[1]s

%[2]s

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[3]s"
  app         = "default"
  description = "fuction test update"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "obs"
  code_url    = format("https://%%s/%%s", opentelekomcloud_obs_bucket.test.bucket_domain_name, opentelekomcloud_obs_bucket_object.test.key)
  agency      = "fg_agency"
  vpc_id      = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.vpc_id
  network_id  = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.network_id

  source_code_hash = opentelekomcloud_obs_bucket_object.test.etag

  tags = {
    foo    = "baar"
    newkey = "value"
  }
}
`, common.DataSourceSubnet, obsConfig, rName)
}

func testAccFgsV2Function_text(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%s"
  app         = "default"
  description = "fuction test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"

  func_code = <<EOF
# -*- coding:utf-8 -*-
import json
def handler (event, context):
    return {
        "statusCode": 200,
        "isBase64Encoded": False,
        "body": json.dumps(event),
        "headers": {
            "Content-Type": "application/json"
        }
    }
EOF
}
`, rName)
}

func testAccFgsV2Function_dependList(rName, description, dependList string) string {
	dependListConfig := "depend_list = []"
	if dependList != "" {
		dependListConfig = fmt.Sprintf("depend_list = [%s]", dependList)
	}

	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_dependency_version_v2" "test" {
  name        = "%[1]s"
  description = "Created by terraform script"
  runtime     = "Python3.9"
  link        = "https://regr-func-graph.obs.eu-de.otc.t-systems.com/requirements.zip"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  description = "%[2]s"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python3.9"
  code_type   = "inline"
  func_code   = "ZGVmIGhhbmRsZXIoZXZlbnQsIGNvbnRleHQpOgogICAgcmV0dXJuICJIZWxsbyBXb3JsZCIK"

  %[3]s
}
`, rName, description, dependListConfig)
}

func testAccFgsV2Function_enableAuthInHeader(rName string, enabled bool) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name                  = "%[1]s"
  app                   = "default"
  description           = "function auth in header test"
  handler               = "-"
  memory_size           = 128
  timeout               = 3
  runtime               = "Custom Image"
  agency                = "fg_agency"
  code_type             = "Custom-Image-Swr"
  enable_auth_in_header = %[2]t

  custom_image {
    url = "%[3]s"
  }
}
`, rName, enabled, common.OTC_BUILD_IMAGE_URL)
}

func testAccFgsV2Function_createByImage_step_1(rName string) string {
	return fmt.Sprintf(`
%[1]s

resource "opentelekomcloud_fgs_function_v2" "create_with_vpc_access" {
  name        = "%[2]s_1"
  app         = "default"
  handler     = "-"
  memory_size = 128
  runtime     = "Custom Image"
  timeout     = 3
  agency      = "fg_agency"
  code_type   = "Custom-Image-Swr"

  custom_image {
    url = "%[3]s"
  }

  vpc_id       = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.vpc_id
  network_id   = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.network_id
  peering_cidr = "10.0.1.0/24"
}

resource "opentelekomcloud_fgs_function_v2" "create_without_vpc_access" {
  name        = "%[2]s_2"
  app         = "default"
  handler     = "-"
  memory_size = 128
  runtime     = "Custom Image"
  timeout     = 3
  agency      = "fg_agency"
  code_type   = "Custom-Image-Swr"

  custom_image {
    url         = "%[3]s"
    command     = "/bin/sh"
    args        = "-args,value"
    working_dir = "/"
  }
}
`, common.DataSourceSubnet, rName, common.OTC_BUILD_IMAGE_URL)
}

func testAccFgsV2Function_createByImage_step_2(rName string) string {
	return fmt.Sprintf(`
%[1]s

# Closs the VPC access
resource "opentelekomcloud_fgs_function_v2" "create_with_vpc_access" {
  name        = "%[2]s_1"
  app         = "default"
  handler     = "-"
  memory_size = 128
  runtime     = "Custom Image"
  timeout     = 3
  agency      = "fg_agency"
  code_type   = "Custom-Image-Swr"

  custom_image {
    url         = "%[3]s"
    command     = "/bin/sh"
    args        = "-args,value"
    working_dir = "/"
  }
}

# Open the VPC access
resource "opentelekomcloud_fgs_function_v2" "create_without_vpc_access" {
  name        = "%[2]s_2"
  app         = "default"
  handler     = "-"
  memory_size = 128
  runtime     = "Custom Image"
  timeout     = 3
  agency      = "fg_agency"
  code_type   = "Custom-Image-Swr"

  custom_image {
    url         = "%[3]s"
    working_dir = "/"
  }

  vpc_id       = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.vpc_id
  network_id   = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.network_id
  peering_cidr = "10.0.1.0/24"
}
`, common.DataSourceSubnet, rName, common.OTC_BUILD_IMAGE_URL_UPDATED)
}

func TestAccFgsV2Function_vpcAccess(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"
	subnetName := "data.opentelekomcloud_vpc_subnet_v1.shared_subnet"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_vpcAccess(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttrPair(resourceName, "vpc_id", subnetName, "vpc_id"),
					resource.TestCheckResourceAttrPair(resourceName, "network_id", subnetName, "network_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
					"agency",
				},
			},
			{
				Config: testAccFgsV2Function_vpcAccessDisabled(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "vpc_id", ""),
					resource.TestCheckResourceAttr(resourceName, "network_id", ""),
				),
			},
		},
	})
}

func testAccFgsV2Function_vpcAccess(rName string) string {
	return fmt.Sprintf(`
%[1]s

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[2]s"
  app         = "default"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python3.9"
  code_type   = "inline"
  func_code   = "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIgKGV2ZW50LCBjb250ZXh0KToKICAgIG91dHB1dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIHJldHVybiBvdXRwdXQ="
  agency      = "fg_agency"
  vpc_id      = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.vpc_id
  network_id  = data.opentelekomcloud_vpc_subnet_v1.shared_subnet.network_id
}
`, common.DataSourceSubnet, rName)
}

func testAccFgsV2Function_vpcAccessDisabled(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%s"
  app         = "default"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python3.9"
  code_type   = "inline"
  func_code   = "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIgKGV2ZW50LCBjb250ZXh0KToKICAgIG91dHB1dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIHJldHVybiBvdXRwdXQ="
  agency      = "fg_agency"
}
`, rName)
}

func TestAccFgsV2Function_strategy(t *testing.T) {
	var (
		f function.FuncGraph

		name         = fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
		resourceName = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFunction_strategy_default(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "max_instance_num", "400"),
				),
			},
			{
				Config: testAccFunction_strategy_defined(name, 1000),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "max_instance_num", "1000"),
				),
			},
			{
				Config: testAccFunction_strategy_update(name, 1000),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "max_instance_num", "1000"),
					resource.TestCheckResourceAttr(resourceName, "timeout", "60"),
				),
			},
			// UpdateMaxInstances doesn't work when max_instance is set to 0
			// Response: 400 "no param has changed"
			// {
			// 	Config: testAccFunction_strategy_defined(name, 0),
			// 	Check: resource.ComposeTestCheckFunc(
			// 		rc.CheckResourceExists(),
			// 		resource.TestCheckResourceAttr(resourceName, "max_instance_num", "0"),
			// 	),
			// },
			{
				Config: testAccFunction_strategy_defined(name, -1),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "max_instance_num", "-1"),
				),
			},
			{
				Config: testAccFunction_strategy_default(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "max_instance_num", "-1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
				},
			},
		},
	})
}

func testAccFunction_strategy_default(name string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 3
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="
}
`, name)
}

func testAccFunction_strategy_defined(name string, maxInstanceNum int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 3
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="
  max_instance_num      = %[2]d
}
`, name, maxInstanceNum)
}

func testAccFunction_strategy_update(name string, maxInstanceNum int) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 60
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="
  max_instance_num      = %[2]d
}
`, name, maxInstanceNum)
}

func TestAccFgsV2Function_versions(t *testing.T) {
	var (
		f function.FuncGraph

		name         = fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
		resourceName = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFunction_versions_step1(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "versions.0.name", "latest"),
				),
			},
			{
				Config: testAccFunction_versions_step2(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "versions.0.name", "latest"),
					resource.TestCheckResourceAttr(resourceName, "versions.0.aliases.0.name", "demo"),
					resource.TestCheckResourceAttr(resourceName, "versions.0.aliases.0.description",
						"This is a description of the demo alias"),
				),
			},
			{
				Config: testAccFunction_versions_step3(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "versions.0.name", "latest"),
					resource.TestCheckResourceAttr(resourceName, "versions.0.aliases.0.name", "demo_update"),
					resource.TestCheckResourceAttr(resourceName, "versions.0.aliases.0.description", ""),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
				},
			},
		},
	})
}

func testAccFunction_versions_step1(name string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 3
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  // Test whether 'plan' and 'apply' commands will report an error when only the version number is filled in.
  versions {
    name = "latest"
  }
}
`, name)
}

func testAccFunction_versions_step2(name string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 3
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  versions {
    name = "latest"

    aliases {
      name        = "demo"
      description = "This is a description of the demo alias"
    }
  }
}
`, name)
}

func testAccFunction_versions_step3(name string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version = "v2"
  name                  = "%[1]s"
  app                   = "default"
  handler               = "index.handler"
  memory_size           = 128
  timeout               = 3
  runtime               = "Python2.7"
  code_type             = "inline"
  func_code             = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  versions {
    name = "latest"

    aliases {
      name = "demo_update"
    }
  }
}
`, name)
}

func testAccFgsV2Function_logConfig(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_logtank_group_v2" "test" {
  group_name  = "%[1]s"
  ttl_in_days = 30
}

resource "opentelekomcloud_logtank_topic_v2" "test" {
  group_id   = opentelekomcloud_logtank_group_v2.test.id
  topic_name = "%[1]s"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  description = "fuction test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"
  func_code   = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  log_group_id   = opentelekomcloud_logtank_group_v2.test.id
  log_topic_id   = opentelekomcloud_logtank_topic_v2.test.id
  log_group_name = opentelekomcloud_logtank_group_v2.test.group_name
  log_topic_name = opentelekomcloud_logtank_topic_v2.test.topic_name

  enable_lts_log = true

  lts_custom_tag = {
    tag1 = "Tag1"
  }
}
`, rName)
}

func testAccFgsV2Function_logConfigUpdate(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_logtank_group_v2" "test" {
  group_name  = "%[1]s"
  ttl_in_days = 30
}

resource "opentelekomcloud_logtank_topic_v2" "test" {
  group_id   = opentelekomcloud_logtank_group_v2.test.id
  topic_name = "%[1]s"
}

resource "opentelekomcloud_logtank_group_v2" "test1" {
  group_name  = "%[1]s-new"
  ttl_in_days = 30
}

resource "opentelekomcloud_logtank_topic_v2" "test1" {
  group_id   = opentelekomcloud_logtank_group_v2.test1.id
  topic_name = "%[1]s-new"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  description = "fuction test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"
  func_code   = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  log_group_id   = opentelekomcloud_logtank_group_v2.test1.id
  log_topic_id   = opentelekomcloud_logtank_topic_v2.test1.id
  log_group_name = opentelekomcloud_logtank_group_v2.test1.group_name
  log_topic_name = opentelekomcloud_logtank_topic_v2.test1.topic_name

  enable_lts_log = true

  lts_custom_tag = {
    tag1 = "Tag1"
    tag2 = "Tag2"
  }
}
`, rName)
}

func testAccFgsV2Function_logConfigTagUpdate(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_logtank_group_v2" "test" {
  group_name  = "%[1]s"
  ttl_in_days = 30
}

resource "opentelekomcloud_logtank_topic_v2" "test" {
  group_id   = opentelekomcloud_logtank_group_v2.test.id
  topic_name = "%[1]s"
}

resource "opentelekomcloud_logtank_group_v2" "test1" {
  group_name  = "%[1]s-new"
  ttl_in_days = 30
}

resource "opentelekomcloud_logtank_topic_v2" "test1" {
  group_id   = opentelekomcloud_logtank_group_v2.test1.id
  topic_name = "%[1]s-new"
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  description = "fuction test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"
  func_code   = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="

  log_group_id   = opentelekomcloud_logtank_group_v2.test1.id
  log_topic_id   = opentelekomcloud_logtank_topic_v2.test1.id
  log_group_name = opentelekomcloud_logtank_group_v2.test1.group_name
  log_topic_name = opentelekomcloud_logtank_topic_v2.test1.topic_name

  enable_lts_log = true

  lts_custom_tag = {
    tag1 = "Tag1"
    tag2 = "Tag2-updated"
  }
}
`, rName)
}

func TestAccFgsV2Function_reservedInstance_version(t *testing.T) {
	var (
		f            function.FuncGraph
		name         = fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
		resourceName = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				Source:            "hashicorp/time",
				VersionConstraint: "0.12.1",
			},
		},
		CheckDestroy: rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_reservedInstance_step1(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_name", "latest"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_type", "version"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.count", "1"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.idle_mode", "true"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.0.count", "2"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.0.cron", "0 */10 * * * ?"),
					resource.TestCheckResourceAttrSet(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.0.start_time"),
					resource.TestCheckResourceAttrSet(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.0.expired_time"),
					resource.TestCheckResourceAttrSet(resourceName, "reserved_instances.0.tactics_config.0.cron_configs.0.name"),
				),
			},
			{
				Config: testAccFgsV2Function_reservedInstance_step2(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.count", "2"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.idle_mode", "false"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.tactics_config.#", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
					"tags",
				},
			},
		},
	})
}

func TestAccFgsV2Function_reservedInstance_alias(t *testing.T) {
	var (
		f               function.FuncGraph
		name            = fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
		updateAliasName = fmt.Sprintf("fgs-acc-%s-updated", acctest.RandString(5))
		resourceName    = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_reservedInstance_alias(name, name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_name", name),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_type", "alias"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.count", "1"),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.idle_mode", "false"),
				),
			},
			{
				Config: testAccFgsV2Function_reservedInstance_alias(name, updateAliasName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_name", updateAliasName),
					resource.TestCheckResourceAttr(resourceName, "reserved_instances.0.qualifier_type", "alias"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
					"tags",
				},
			},
		},
	})
}

func testAccFgsV2Function_reservedInstance_step1(rName string) string {
	return fmt.Sprintf(`
# Using the current time as the start time.
resource "time_static" "test" {}

# Using the current time one day later as the expiration time.
resource "time_offset" "test" {
  offset_days = 1
}

resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Node.js16.17"
  code_type   = "inline"

  reserved_instances {
    qualifier_type = "version"
    qualifier_name = "latest"
    count          = 1
    idle_mode      = true

    tactics_config {
      cron_configs {
        name         = "scheme-waekcy"
        cron         = "0 */10 * * * ?"
        start_time   = time_static.test.unix
        expired_time = time_offset.test.unix
        count        = 2
      }
    }
  }
}
`, rName)
}

func testAccFgsV2Function_reservedInstance_step2(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%s"
  app         = "default"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Node.js16.17"
  code_type   = "inline"

  reserved_instances {
    qualifier_type = "version"
    qualifier_name = "latest"
    count          = 2
    idle_mode      = false
  }
}
`, rName)
}

func testAccFgsV2Function_reservedInstance_alias(rName string, aliasName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%[1]s"
  app         = "default"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Node.js16.17"
  code_type   = "inline"

  versions {
    name = "latest"

    aliases {
      name = "%[2]s"
    }
  }

  reserved_instances {
    qualifier_type = "alias"
    qualifier_name = "%[2]s"
    count          = 1
    idle_mode      = false
  }
}
`, rName, aliasName)
}

func TestAccFgsV2Function_EnableDynamicMemory(t *testing.T) {
	var (
		f function.FuncGraph

		name         = fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
		resourceName = "opentelekomcloud_fgs_function_v2.test"
	)

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFunction_EnableDynamicMemory(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "enable_dynamic_memory", "true"),
					resource.TestCheckResourceAttr(resourceName, "enable_class_isolation", "true"),
				),
			},
		},
	})
}

func testAccFunction_EnableDynamicMemory(name string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  functiongraph_version  = "v2"
  name                   = "%[1]s"
  app                    = "default"
  handler                = "index.handler"
  memory_size            = 128
  timeout                = 3
  runtime                = "Python2.7"
  code_type              = "inline"
  func_code              = "dCA9ICdIZWxsbyBtZXNzYWdlOiAnICsganN="
  enable_dynamic_memory  = true
  enable_class_isolation = true
}
`, name)
}

func TestAccFgsV2Function_initializer(t *testing.T) {
	var f function.FuncGraph
	randName := fmt.Sprintf("fgs-acc-%s", acctest.RandString(5))
	resourceName := "opentelekomcloud_fgs_function_v2.test"

	rc := common.InitResourceCheck(
		resourceName,
		&f,
		getResourceObj,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccFgsV2Function_initializer(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "initializer_handler", "index.initializer"),
					resource.TestCheckResourceAttr(resourceName, "initializer_timeout", "30"),
				),
			},
			{
				// Removing the initializer arguments must disable the function initialization.
				Config: testAccFgsV2Function_initializerDisabled(randName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "initializer_handler", ""),
					resource.TestCheckResourceAttr(resourceName, "initializer_timeout", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"app",
					"func_code",
				},
			},
		},
	})
}

func testAccFgsV2Function_initializer(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name                = "%s"
  app                 = "default"
  description         = "function initializer test"
  handler             = "index.handler"
  memory_size         = 128
  timeout             = 3
  runtime             = "Python2.7"
  code_type           = "inline"
  initializer_handler = "index.initializer"
  initializer_timeout = 30

  func_code = <<EOF
# -*- coding:utf-8 -*-
import json
def initializer(context):
    return

def handler (event, context):
    return {
        "statusCode": 200,
        "isBase64Encoded": False,
        "body": json.dumps(event),
        "headers": {
            "Content-Type": "application/json"
        }
    }
EOF
}
`, rName)
}

func testAccFgsV2Function_initializerDisabled(rName string) string {
	return fmt.Sprintf(`
resource "opentelekomcloud_fgs_function_v2" "test" {
  name        = "%s"
  app         = "default"
  description = "function initializer test"
  handler     = "index.handler"
  memory_size = 128
  timeout     = 3
  runtime     = "Python2.7"
  code_type   = "inline"

  func_code = <<EOF
# -*- coding:utf-8 -*-
import json
def initializer(context):
    return

def handler (event, context):
    return {
        "statusCode": 200,
        "isBase64Encoded": False,
        "body": json.dumps(event),
        "headers": {
            "Content-Type": "application/json"
        }
    }
EOF
}
`, rName)
}
