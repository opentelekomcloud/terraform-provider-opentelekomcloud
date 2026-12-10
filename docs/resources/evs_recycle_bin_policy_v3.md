---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_policy_v3"
sidebar_current: "docs-opentelekomcloud-resource-evs-recycle-bin-policy-v3"
description: |-
  Manages the project-wide EVS recycle bin policy within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_policy_v3

Manages the EVS recycle bin policy for the authenticated project and region.
Declare only one instance of this resource per project.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/updating_a_recycle_bin_policy.html).

~> This resource changes a project-wide policy. Destroying it disables the recycle
bin but does not permanently delete or recover disks. The recycle bin must be empty
before it can be disabled; otherwise destruction fails and the resource remains in
Terraform state. Recover or permanently delete retained disks separately.

## Example Usage

```hcl
resource "opentelekomcloud_evs_recycle_bin_policy_v3" "policy" {
  switch         = true
  threshold_time = 7
  keep_time      = 14
}
```

## Argument Reference

* `switch` - (Required, Boolean) Whether the recycle bin is enabled.

* `threshold_time` - (Optional, Integer) Minimum disk age in days before a deleted
  disk can enter the recycle bin. Valid values are `1` through `1000`.

* `keep_time` - (Optional, Integer) Retention period in days before a recycled disk
  is permanently deleted. Valid values are `1` through `365`.

Omitted retention settings are read from the existing server policy rather than
overwritten. The API documents a default of `7` days for both settings.

## Attribute Reference

* `id` - The authenticated project ID.
* `region` - The region of the policy.

## Import

Import the policy using the authenticated project ID:

```bash
terraform import opentelekomcloud_evs_recycle_bin_policy_v3.policy <project_id>
```
