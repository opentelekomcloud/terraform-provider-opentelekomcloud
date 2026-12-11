---
subcategory: "Cloud Search Service (CSS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_css_log_configuration_v1"
sidebar_current: "docs-opentelekomcloud-resource-css-log-configuration-v1"
description: |-
  Manages a CSS log backup configuration resource within T-Cloud Public (formerly OpenTelekomCloud).
---

Up-to-date reference of API arguments for CSS cluster logging you can get at
[documentation portal](https://docs.otc.t-systems.com/cloud-search-service/api-ref/api_v1/log_management/index.html#)

# opentelekomcloud_css_log_configuration_v1

Manages a CSS cluster log backup-to-OBS configuration within T-Cloud Public (formerly OpenTelekomCloud).

Log backup stores the cluster logs in an OBS bucket. The OBS bucket must exist and an
IAM agency granting the cluster access to the bucket must be created in advance.

-> **Note:** Every change of this resource (enable, reconfigure, automatic backup
policy, disable) restarts or reconfigures the cluster. Terraform waits until the
cluster is active again after each operation, so applies can take a while.

## Example Usage

```hcl
variable "cluster_id" {}
variable "obs_bucket" {}

resource "opentelekomcloud_css_log_configuration_v1" "config" {
  cluster_id = var.cluster_id
  bucket     = var.obs_bucket
  agency     = "css_obs_agency"
  base_path  = "css/log"
  period     = "16:00 GMT+01:00"
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required, String, ForceNew) The id of the CSS cluster to configure log backup for.

* `bucket` - (Required, String) The name of the OBS bucket to which logs are backed up.

* `agency` - (Required, String) The name of the IAM agency through which the cluster accesses
  the OBS bucket. The agency must delegate OBS access to the CSS service
  (`opentelekomcloud.css.service.otc.t-systems.com`).

* `base_path` - (Required, String) The path within the OBS bucket where logs are stored.

* `period` - (Optional, String) The daily start time of the automatic log backup,
  e.g. `16:00 GMT+01:00`. Setting it enables the automatic backup policy;
  removing it disables the policy.

## Attributes Reference

In addition to the arguments above, the following attribute is exported:

* `id` - The id of the CSS cluster.

## Import

CSS log configuration can be imported using the cluster id:

```shell
terraform import opentelekomcloud_css_log_configuration_v1.config <cluster_id>
```
