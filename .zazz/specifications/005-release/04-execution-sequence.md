# 005-release, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

No new code; the first record is SC1 from the cold clone:

```text
SC1: clone, build, start, stop on a cold cache → exit 0; nothing left behind (listing before and after)
```

The same three acts are the first record of `VCX-go`, from the directory the publication wrote:

```text
SC1 on the published tree: build, start, stop on a cold cache → exit 0; nothing left behind (listing before and after)
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Revision**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.

**Phase 2: Verification**

2.1. The cold clone (D-1); SC1 to SC13 in order, each recorded.
2.2. The warm run for NFR-7; D-7's scratch run.

**Phase 3: The publication**

3.1. From the same clean clone, the publication into a directory, twice; the two trees compared by hash (AC7).
3.2. The diff of the two trees, read (AC5); one leak placed on a scratch copy, and the failing run of the check recorded (AC6).
3.3. `VCX-go` in that directory: built, started, exercised and stopped, nothing left behind (AC8, AC9). Nothing is pushed.

**Phase 4: Documentation**

4.1. Documentation from the record; durable documents; the application's own files in `application/`.
4.2. The publication once more from the branch's new tip, so that the record is of what the owner merges.

**Phase 5: Review**

5.1. The two verifiers; ready for the owner; the tag proposed.

**After the merge, and only on the owner's word** (D-9, D-11): from a clean clone of the key's `main`, one publication: one commit that names the key's commit, on a branch pushed to `VCX-go`, and one pull request there, which the owner merges; the evidence in the key's run log and in that pull request's body. The commit the publication takes is the one the last rehearsal was made on; if `main` has moved since, the publication waits for a new rehearsal and for the owner's word (D-9). Then, `VCX-go` being on GitHub since the owner created it, on 2026-12-08, the record of a clean clone of its own, and its CI green on its `main` (AC9). Last the tag: one version number, by the owner's hand, on both repositories (D-9).
