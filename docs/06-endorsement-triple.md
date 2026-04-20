# Endorsed triples — augmenting evidence (companion to lesson `06-endorsement-triple`)

## TL;DR — Reference vs Endorsed at a glance

The CBOR **shape** is identical (environment + measurements). The **meaning** is
different:

| | **Reference-triple** (lesson 05) | **Endorsed-triple** (this lesson) |
|---|---|---|
| Mental model | "Evidence MUST MATCH this value." | "If Evidence is otherwise accepted, the supplier asserts these additional facts." |
| Primary verb | **compare** | **augment / attach** |
| Typical `mval` fields | `digests`, `version`, `raw-value`, `svn.exact-value` | `svn.min-value`, `flags`, `mac-addr`, `serial-number`, `ueid` |
| Role in an Attestation Result | Determines **pass/fail** of the Evidence. | Adds **extra claims** that the Verifier can emit alongside pass/fail. |
| CoMID location | `triples.reference-values` (map key `0`) | `triples.endorsed-values` (map key `1`) |

**Rule of thumb:** if the field answers *"did this match?"*, it belongs in a
reference triple. If it answers *"what else can the Relying Party learn about
this attester?"*, it belongs in an endorsement.

**Concrete contrast:** a firmware SHA-256 goes in a reference-triple (Verifier
must hash the reported image and compare). A minimum-SVN policy or an
`is-secure=true` requirement goes in an endorsement (Verifier doesn't compute
it — the supplier simply asserts it, and the Verifier carries the assertion
forward or enforces it as policy, depending on the profile).

---

## 2. When to use endorsed-triples

### Scenario 1: Minimum firmware security version

```json
{
  "environment": {
    "class": {
      "id": { "type": "uuid", "value": "acme-device-uuid" }
    }
  },
  "measurements": [
    {
      "value": {
        "svn": { "type": "min-value", "value": 3 }
      }
    }
  ]
}
```

**Meaning:** "Evidence for devices of class `acme-device-uuid` must have SVN >=
3, otherwise reject." The device can report SVN=7 or SVN=10; both pass. But if
it reports SVN=2, Verifier rejects (security downgrade).

### Scenario 2: Firmware must be in secure mode

```json
{
  "environment": {
    "class": {
      "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" }
    }
  },
  "measurements": [
    {
      "value": {
        "flags": { "is-secure": true }
      }
    }
  ]
}
```

**Meaning:** "Endorsement requires is-secure=true in the evidence. If evidence
shows is-secure=false, reject."

### Scenario 3: Combination

```json
{
  "environment": {
    "class": {
      "id": { "type": "uuid", "value": "model-uuid" }
    }
  },
  "measurements": [
    {
      "value": {
        "svn": { "type": "min-value", "value": 2 },
        "flags": { "is-secure": true }
      }
    }
  ]
}
```

**Meaning:** "Evidence SVN must be >= 2 *AND* is-secure must be true."

---

## 3. The flags object

Endorsed-triples commonly use `flags` to mandate certain device states:

```json
"flags": {
  "is-secure": true,
  "is-debug": false,
  "is-configured": true,
  "is-recovery": false,
  "is-replay-protected": true,
  "is-integrity-protected": true
}
```

All fields are optional. **If present, the Evidence flag value must match the
endorsed value.**

| Flag | Type | Meaning |
|------|------|---------|
| `is-configured` | bool / null | Device provisioned |
| `is-secure` | bool / null | Device in secure/trusted execution mode |
| `is-recovery` | bool / null | Device in recovery/bootloader |
| `is-debug` | bool / null | Debug features enabled (true = bad) |
| `is-replay-protected` | bool / null | Evidence has replay counter/timestamp |
| `is-integrity-protected` | bool / null | Evidence signed/authenticated |
| `is-runtime-meas` | bool / null | Measurement taken at run time (as opposed to boot) |
| `is-immutable` | bool / null | Component is immutable (e.g. ROM) |
| `is-tcb` | bool / null | Component is part of the Trusted Computing Base |

**Gotcha:** `null` means "I don't care about this flag". `true` means "must be
true". `false` means "must be false".

---

## 4. SVN types in endorsed-triples

### min-value

```json
"svn": { "type": "min-value", "value": 2 }
```

**Verifier logic:** Accept Evidence if evidence.svn >= 2.

### exact-value

```json
"svn": { "type": "exact-value", "value": 5 }
```

**Verifier logic:** Accept Evidence if evidence.svn == 5 (less common in
endorsements; more common in reference-triples).

---

## 5. Building lesson 06's CoMID

Lesson 06 asks for **one** endorsed-value in a CoMID with:

- `environment.class.id.type == "uuid"`
- one measurement with `svn` of type `min-value` and value `>= 2`
- the same measurement with `flags.is-secure == true`

The skeleton is a standard CoMID (tag-identity + one tagCreator entity) whose
`triples` object has an `endorsed-values` array with **exactly one** entry
shaped like Scenario 3 above. Fill in your own UUID, pick any min-svn `>= 2`,
and run the check.

---

## 6. Difference from reference-triples in practice

**Reference-triple + Evidence = Acceptance check:**
```
Evidence digest = reference digest? (exact match)
Evidence SVN >= reference min-svn? (constraint)
```

**Endorsed-triple + Evidence = Acceptance check:**
```
Evidence SVN >= endorsed min-svn?
Evidence flags match endorsed flags?
(No digest comparison — endorsement doesn't define truth, it augments it.)
```

**Typical flow:**
1. Evidence arrives claiming SVN=7, is-secure=true.
2. Reference-triple says digest=X (matches Evidence ✓).
3. Endorsed-triple says min-svn=3 (7 >= 3 ✓) and is-secure must be true
   (Evidence is true ✓).
4. All checks pass → **Accept**.

---

## 7. Further reading

- [draft-ietf-rats-corim §5.1.2.4 — Endorsed Triples](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
