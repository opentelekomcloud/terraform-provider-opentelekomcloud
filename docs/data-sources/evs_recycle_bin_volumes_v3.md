---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_volumes_v3"
sidebar_current: "docs-opentelekomcloud-datasource-evs-recycle-bin-volumes-v3"
description: |-
  Lists EVS disks in the recycle bin within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_volumes_v3

Lists recycled EVS disks for the authenticated project and region. Empty results
return an empty list rather than an error. No disks are recovered or deleted.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/querying_details_about_all_evs_disks_in_the_recycle_bin.html).

## Example Usage

```hcl
data "opentelekomcloud_evs_recycle_bin_volumes_v3" "disks" {
  service_type = "EVS"
  status       = "restorable"
  limit        = 100
}
```

## Argument Reference

* `name` - (Optional, String) Disk name filter, up to 64 characters.
* `status` - (Optional, String) Disk status filter.
* `availability_zone` - (Optional, String) Availability zone filter.
* `service_type` - (Optional, String) Service filter. The supported value is `EVS`.
* `limit` - (Optional, Integer) Page size, from `1` to `1000`. Defaults to `1000`.
  All pages are retrieved; this is not a cap on the returned list.
* `offset` - (Optional, Integer) Starting pagination offset. Defaults to `0`.

## Attribute Reference

* `id` - Stable identifier derived from the project, region, and query parameters,
  independent of the returned disk IDs.
* `region` - Region of the query.
* `volume_count` - Number of disks returned, after the starting offset.
* `volumes` - Disk records, sorted by ID, with the following attributes:
  `id`, `name`, `description`, `status`, `multiattach`, `size`, `metadata`,
  `bootable`, `tags`, `availability_zone`, `created_at`, `service_type`,
  `updated_at`, `volume_type`, `enterprise_project_id`, `plan_delete_at`,
  `pre_deleted_at`, `volume_image_metadata`, `wwn`, and `attachments`.

The disk attributes use the same representations as
[opentelekomcloud_evs_recycle_bin_volume_v3](evs_recycle_bin_volume_v3.md).
In particular, metadata string values are preserved directly and non-string
values are compact JSON strings. `multiattach` is a string for either API
representation. Timestamps retain the API format.

Each attachment contains `attached_at`, `attachment_id`, `device`, `host_name`,
`id`, `server_id`, and `volume_id`.
