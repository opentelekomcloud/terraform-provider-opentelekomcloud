---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_volume_revert_v3"
sidebar_current: "docs-opentelekomcloud-resource-evs-recycle-bin-volume-revert-v3"
description: |-
  Recovers an EVS disk from the recycle bin once within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_volume_revert_v3

Executes one disk recovery using SDK `Recover`, which sends
`POST /v3/{project_id}/recycle-bin-volumes/{volume_id}/revert`. A receipt is stored
in Terraform state after the API returns `204 No Content`.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/recovering_a_single_disk_from_the_recycle_bin.html).

~> This resource is an action receipt, not a managed disk. Refresh never repeats
recovery or checks for disk drift. Destroy only removes the receipt from state;
it does not delete the recovered disk or return it to the recycle bin.
Changing `volume_id` replaces the receipt and recovers the newly selected disk.
Explicit replacement or losing state can attempt the action again; API errors,
including a missing recycled disk, are propagated rather than treated as success.
The receipt records API success, not subsequent disk status polling.

## Example Usage

```hcl
resource "opentelekomcloud_evs_recycle_bin_volume_revert_v3" "recover" {
  volume_id = var.recycled_volume_id
}
```

Do not manage the same disk with both delete and revert action resources.
To empty a bin before disabling its policy, order the disk actions before policy
destruction; destroying these action resources alone does not empty the bin.

## Argument Reference

* `volume_id` - (Required, String, ForceNew) UUID of the recycled disk to recover.
  The disk must belong to the authenticated project and region.

## Attribute Reference

* `id` - The action receipt ID in the form `<project_id>/<volume_id>`.
* `region` - The region in which recovery was requested.

## Import

Import is not supported. An existing disk or a previous recovery cannot be
imported as proof that Terraform executed this action.
