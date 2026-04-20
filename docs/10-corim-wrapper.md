# CoRIM wrapper — the envelope (companion to lesson 10)

The **CoRIM envelope** (or `corim-map` in the spec) is the outer container
that holds zero or more CoMIDs, CoSWIDs, and other identity tags. It also
declares a profile, validity window, and metadata about who created it.

---

## 1. Unsigned CoRIM map structure

An **unsigned** CoRIM is identified by CBOR **tag 501**. Its fields use **integer keys**
in CBOR, but we work with JSON which uses **string names**.

| JSON key | CBOR key | Type | Required? | Notes |
|----------|----------|------|-----------|-------|
| `corim-id` | 0 | string (URI or UUID) | Yes | Unique identifier for this manifest (CDDL name: `id`) |
| `tags` | 1 | array | Yes | Array of CBOR-tagged byte strings (each is a CoMID/CoSWID/CoTL) |
| `dependent-rims` | 2 | array | No | List of `{href, thumbprint}` pointers to other CoRIMs |
| `profile` | 3 | string (URI or OID) | No | Profile identifier (e.g., PSA IoT Profile) |
| `validity` | 4 | object | No | `{not-before?, not-after}` time window (RFC 3339). CDDL name: `rim-validity`; veraison JSON shortens it to `validity`. |
| `entities` | 5 | array | No | Who produced this CoRIM (distinct from per-tag entities) |

**Unsigned:** This is before signing. Once signed with COSE_Sign1 (tag 18), it
becomes a **signed CoRIM**. The payload inside the COSE_Sign1 is the **same**
tag-501 `unsigned-corim-map` — the current draft has removed the separate
"signed-corim" tag number that older drafts (500/502) used. See lesson 11.

---

## 2. Profile identifier

The `profile` field identifies which CoRIM **profile** is in use. A profile
defines constraints and expectations (e.g., "PSA IoT RIM Profile v1"). It can
be:

- **URI:** `"http://example.com/profiles/my-profile"` (most common)
- **OID:** `"1.3.6.1.4.1.99999.1"` (dotted decimal)

Multiple profiles can apply (stored as an array in CBOR).

---

## 3. Validity window (RFC 3339 timestamps)

The `rim-validity` object defines a time window:

```json
{
  "validity": {
    "not-before": "2026-01-17T00:00:00Z",
    "not-after":  "2027-01-17T00:00:00Z"
  }
}
```

- Both fields are **optional** but at least one should be present.
- Format: [RFC 3339](https://tools.ietf.org/html/rfc3339) (ISO 8601).
- Examples:
  - `"2026-05-17T00:00:00Z"` — 17 May 2026, UTC
  - `"2026-05-17T14:30:45+01:00"` — with timezone offset
  - `"2026-05-17T00:00:00.000Z"` — with milliseconds

A Verifier checks: `now >= not-before && now <= not-after` to reject expired manifests.

---

## 4. CoRIM entities (manifest-creator / manifest-signer)

Entities in the CoRIM describe who **created** or **signed the manifest**
(distinct from the `tag-creator` role in a CoMID). Each entity must have:

| Field | Type | Notes |
|-------|------|-------|
| `name` | string | Human name or organization |
| `regid` | string (optional) | Registration ID (usually a URI, e.g., `https://acme.example`) |
| `roles` | array | One or more role strings |

**CoRIM entity roles — spec vs veraison JSON:**

| Role (veraison JSON) | Spec name (CDDL) | CBOR int | Meaning |
|----------------------|------------------|---------:|---------|
| `manifestCreator`    | `manifest-creator` | 1       | Created the CoRIM manifest content |
| `manifestSigner`     | `manifest-signer`  | 2       | Signed the CoRIM manifest (the RVP) |

> **Spec vs veraison JSON:** The CoRIM CDDL defines these role names in
> kebab-case (`manifest-creator`, `manifest-signer`). The veraison library's
> JSON binding uses camelCase (`manifestCreator`, `manifestSigner`). The
> library maps the JSON names to the spec's kebab-case (and ultimately to
> the CBOR integer labels) on serialization. **Write the camelCase form
> in your JSON.**

These are **different** from CoMID roles like `tagCreator`, `creator`,
`maintainer` — those live in each CoMID's own `entities` array, not here.

---

## 5. Tags array — CBOR-tagged byte strings

The `tags` field is an **array**, and each element is a **CBOR-tagged byte string**:

```
tags: [
  << 506( comid-map ) >>,        ← CoMID (tag 506)
  << 506( comid-map ) >>,
  << 505( coswid-map ) >>,       ← CoSWID (tag 505)
  << 508( cotl-map ) >>          ← CoTL (tag 508)
]
```

Each `<< … >>` represents a bstr-wrapped CBOR encoding:
1. The inner map (e.g., CoMID) is serialized to CBOR
2. Wrapped with its tag (506, 505, 508, etc.)
3. The result is wrapped as CBOR bytes

When you load `tags` from JSON, you're supplying the maps; the tool handles encoding.

---

## 6. Complete CoRIM example (unsigned)

This matches the lesson 10 exercise expectations:

```json
{
  "corim-id": "example.com/my-corim/1",
  "profile": "http://example.com/profiles/my-profile",
  "validity": {
    "not-after": "2026-05-17T00:00:00Z"
  },
  "entities": [
    {
      "name": "ACME Ltd.",
      "regid": "https://acme.example",
      "roles": ["manifestCreator"]
    }
  ]
}
```

### What the tool checks:
- `corim-id == "example.com/my-corim/1"`
- `profile == "http://example.com/profiles/my-profile"`
- `rim-validity.not-after` is > 20 days from now
- At least one entity has role `"manifestCreator"`
- The structure passes `UnsignedCorim.Valid()` (structural validation)
- Round-trips to CBOR and back

---

## 7. With a CoMID payload

In the lesson, you'll provide both `corim.json` (the wrapper) and `comid.json`
(the reference-value triple). The tool:

1. Loads your CoRIM JSON
2. Loads and validates the CoMID JSON
3. Serializes the CoMID to CBOR
4. Builds an `UnsignedCorim` and adds the CoMID to its `tags` array
5. Validates the whole structure

Example `comid.json` (provided in lesson 10 scaffold):

```json
{
  "tag-identity": { "id": "example.com/reuse/1" },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "reference-values": [
      {
        "environment": { "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" } } },
        "measurements": [ { "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] } } ]
      }
    ]
  }
}
```

---

## 8. Note on signing

This lesson deals with **unsigned** CoRIM. To create a **signed** CoRIM
(with COSE_Sign1), see lesson 11 (`docs/11-cose-sign.md`).

The tool's JSON+CBOR serialization handles:
- `corim.json` → UnsignedCorim
- CoMID JSON → CBOR tag 506
- Package both together
- Signing happens in the next lesson

---

## 9. Further reading

- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
- [RFC 3339 — Date and Time on the Internet: Timestamps](https://www.rfc-editor.org/rfc/rfc3339)
- [RFC 8949 — Concise Binary Object Representation (CBOR)](https://www.rfc-editor.org/rfc/rfc8949)
