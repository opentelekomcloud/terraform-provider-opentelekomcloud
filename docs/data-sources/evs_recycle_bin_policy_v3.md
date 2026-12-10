---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_policy_v3"
sidebar_current: "docs-opentelekomcloud-datasource-evs-recycle-bin-policy-v3"
description: |-
  Reads the project-wide EVS recycle bin policy within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_policy_v3

Reads the EVS recycle bin policy for the authenticated project and region without
changing it. A disabled policy is returned normally.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/querying_a_recycle_bin_policy.html).

## Example Usage

```hcl
data "opentelekomcloud_evs_recycle_bin_policy_v3" "policy" {}

output "recycle_bin_enabled" {
  value = data.opentelekomcloud_evs_recycle_bin_policy_v3.policy.switch
}
```

## Argument Reference

This data source has no configurable arguments.

## Attribute Reference

* `id` - The authenticated project ID.
* `switch` - Whether the recycle bin is enabled.
* `threshold_time` - Minimum disk age in days before a deleted disk can enter the
  recycle bin.
* `keep_time` - Retention period in days before a recycled disk is permanently
  deleted.
* `region` - The region of the policy.
