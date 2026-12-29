# Individual space approvers

## Overview

Area administrators can assign individual users alongside approver groups for any
bookable space. This avoids maintaining a single-user group for each employee
responsible for a desk, meeting room, or other resource.

## Goals

- Support groups, individuals, both sources, or no configured approvers.
- Use the same designated-user resolution for approval authority, pending lists,
  counts, and notification selection, without duplicate bookings or recipients.
- Preserve organization boundaries, existing permission levels and feature settings.

## Non-Goals

- Automatic approval of an approver's own booking.
- New permissions, individual allowed bookers, or changed approval semantics.

## Product Decisions

The existing groups feature setting gates the internal-booking approval requirement
for both sources. With that setting enabled, any configured group or individual
requires approval; even an empty configured group counts. Disabling the setting
changes new internal-booking requirements, without revoking authority over requests
already pending. Public bookings always require approval, including spaces with no
configured approver. A single approval is sufficient.

Assignment does not grant permissions. Approval **write** allows a user to decide
on bookings for spaces designating that user directly or through group membership.
Approval **admin** covers all spaces in the organization. Approval **read** alone
cannot approve. Notification recipients are designated users with the existing
approval notification preference enabled, independently of approval permission.
Organization-wide authority alone does not opt a user into notifications.

## Existing System Constraints

- `SpaceService.RequiresApproval` and `GetApprovalRequirements` govern internal
  booking creation, changes, recurring bookings, and availability indicators.
- `BookingService.CanApproveBookingsInSpace`, `GetPendingApprovals`, and
  `GetPendingApprovalsCount` distinguish designated approvers from administrative authority.
- `SpaceStore` owns the shared `spaceApproverUsers` SQL relationship. Pending
  queries use set membership, so overlapping assignments do not multiply rows.
- `BookingRouter.sendApprovalRequestNotifications` uses the service's opt-in
  recipient resolution. Existing notification events remain unchanged; recurring
  pending bookings do not introduce a new notification event.
- `spaces_approvers(space_id, group_id)` retains its existing data and endpoints.
- The space editor saves through the per-item bulk endpoint. A failed item leaves
  its editor changes pending; the bulk operation is not an all-items transaction.

## Data Model Changes

Schema version 74 adds:

```sql
CREATE TABLE spaces_user_approvers (
  space_id uuid NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (space_id, user_id)
);
CREATE INDEX idx_spaces_user_approvers_user_id ON spaces_user_approvers(user_id);
```

The space's location and user's organization must match. Services validate this
before writing; the repository rechecks references inside the replacement
transaction. It locks the space to serialize replacements and locks referenced
users and groups against concurrent deletion. Foreign keys remove assignments
when users or spaces are deleted, including organization deletion.

## API Changes

Single-space creation/update and bulk operations accept:

```json
{
  "approverGroupIds": [],
  "approverUserIds": []
}
```

For `approverUserIds`, omitted or `null` preserves existing assignments; `[]` clears
them. Duplicate, malformed, nonexistent, and foreign-organization references are
rejected. The space and both supplied assignment sets are saved in one transaction, so a
failed replacement leaves the previous configuration intact and failed creation
leaves no empty space behind.

Single-space requests retain their legacy behavior of ignoring `approverGroupIds`,
including an explicit empty list. Use the group endpoints or bulk operations to
edit groups. Bulk requests retain the existing group-list replacement semantics,
including clearing omitted groups.
The group-specific `/approver` endpoints retain their existing contracts and never
modify individual assignments.

Space detail/list responses include `approverUserIds` and minimal `approverUsers`
display identities (`id`, `email`, `firstname`, `lastname`) for area readers or
higher. Ordinary booking users receive neither individual IDs nor identities.
Area administrators can search users for the picker without separate user-management
permission. Configuration remains restricted to area administrators.

## UI Changes

The space editor has separate **Approver groups** and **Individual approvers**
controls using the existing group/user typeaheads. Selections survive save/reload;
map, table, and spreadsheet indicators include either source. The controls use the
existing feature gate. Disabling it does not clear saved individual assignments.
Already-selected users and groups are excluded from search results; removing an
entry makes it selectable again.

## Integration Points

The plugin host API continues to create bookings through `BookingService` and thus
uses the same approval requirement. Standard changes to space or booking times
reevaluate approval; unchanged space/times preserve the previous status. Public
booking approval remains mandatory. User notification preferences and per-recipient
language/date formatting retain their existing behavior.
