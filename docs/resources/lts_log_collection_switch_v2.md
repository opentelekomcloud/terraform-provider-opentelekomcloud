---
subcategory: "Log Tank Service (LTS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_lts_log_collection_switch_v2"
sidebar_current: "docs-opentelekomcloud-resource-lts-log-collection-switch-v2"
description: |-
  Use this resource to enable or disable log collection beyond free quota within OpenTelekomCloud.
---

# opentelekomcloud_lts_log_collection_switch_v2

Use this resource to enable or disable log collection beyond free quota within OpenTelekomCloud.

-> This resource is only a one-time action resource for enabling or disabling log collection switch. Deleting this
   resource will not clear the corresponding request record, but will only remove the resource information from the
   tfstate file.

## Example Usage

```hcl
resource "opentelekomcloud_lts_log_collection_switch_v2" "test" {
  action = "enable"
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String, ForceNew) Specifies the region in which to create the resource.
  If omitted, the provider-level region will be used.
  Changing this creates a new resource.

* `action` - (Required, String, NonUpdatable) Specifies the operation type of the log collection switch.
  The valid values are as follows:
  + **enable**
  + **disable**

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The resource ID.
