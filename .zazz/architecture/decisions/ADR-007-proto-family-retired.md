# ADR-007 — `PROTO-001` to `PROTO-003` are retired, not renamed

**Status:** Accepted as the default of Q5, 2026-12-03
**Date:** 2026-12-03

## Context

VCX-nestjs has three prototype-pollution scenarios: `PROTO-001` (`setPreferenceByPath`), `PROTO-002` (`updateNotificationSettings`) and `PROTO-003` (`setChannelByPath`). Go has no prototype chain. The proposal's first draft offered a walk into a map under a `PATH` name, which is mass assignment, already shown by `ACCESS-004`, `ACCESS-010` and `MONGO-006`.

## Decision

- The three IDs are retired. Each is a catalogue entry with `status: "not-ported"` and the reason: *Go has no prototype chain; the weakness of this name cannot exist.*
- `PROTO-002`'s operation, `updateNotificationSettings(settings: String!)`, carries `SHARED-002` (CWE-471: the parsed settings merged into the package-level defaults map, not a copy), with `formerly: "PROTO-002"`.
- `setPreferenceByPath` and `setChannelByPath` stay in the API, built safely (segment by segment, an allowlist), and are counted among the safe operations.

## Options considered

| Option | Why not |
| --- | --- |
| Rename the family `PATH` and keep the IDs | Keeps a link to the first lab, and breaks the rule that **an ID means the same weakness in both labs** |
| Drop the three operations | Schema parity would fail, and the API would no longer be the first lab's |

## Consequences

- 74 of the first lab's 77 IDs are built here.
- The catalogue schema gains `status: "not-ported"` with a `reason`, and `formerly` ([ADR-008](ADR-008-owasp-dual-mapping.md) lists the new fields: five when this record was written, and six since the two repositories were decided on 2026-12-06, the sixth being the key's own, and seven since 2026-12-10, the seventh being `sites`).
- The OWASP A08 coverage that `PROTO` gave the first lab is carried here by `DESER-001` and `SHARED-002`.
