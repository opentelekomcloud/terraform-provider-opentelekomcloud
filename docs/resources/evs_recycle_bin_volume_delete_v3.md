---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_volume_delete_v3"
sidebar_current: "docs-opentelekomcloud-resource-evs-recycle-bin-volume-delete-v3"
description: |-
  Permanently deletes an EVS disk from the recycle bin once within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_volume_delete_v3

Executes one permanent deletion using
`DELETE /v3/{project_id}/recycle-bin-volumes/{volume_id}` and stores a receipt in
Terraform state after the API returns `204 No Content`.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/deleting_a_disk_from_the_recycle_bin.html).

~> **Permanent deletion is irreversible.** This resource is an action receipt,
not a managed disk. Refresh never repeats the deletion or checks for drift.
Destroy only removes the receipt from state and cannot restore the disk.
Changing `volume_id` replaces the receipt and deletes the newly selected disk.
Explicit replacement or losing state can attempt the action again; API errors,
including a missing disk, are propagated rather than treated as success.

## Example Usage

```hcl
resource "opentelekomcloud_evs_recycle_bin_volume_delete_v3" "delete" {
  volume_id = var.recycled_volume_id
}
```

Do not manage the same disk with both delete and revert action resources.
To empty a bin before disabling its policy, order the disk actions before policy
destruction; destroying these action resources alone does not empty the bin.

## Argument Reference

* `volume_id` - (Required, String, ForceNew) UUID of the recycled disk to
  permanently delete. The disk must belong to the authenticated project and region.

## Attribute Reference

* `id` - The action receipt ID in the form `<project_id>/<volume_id>`.
* `region` - The region in which the deletion was requested.

## Import

Import is not supported. An existing disk or a previous deletion cannot be
imported as proof that Terraform executed this action.
