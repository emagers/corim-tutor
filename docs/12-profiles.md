# Profiles — CoRIM extension for specific ecosystems (companion to lesson `12-profiles`)

This page explains what a profile is, how it identifies itself, where it appears
in a CoRIM, and what Verifier behavior is required when encountering profiles.

---

## 1. What is a profile?

A CoRIM **profile** is a set of rules that narrow or extend the base CoRIM
syntax for a **specific attestation ecosystem** (PSA, CCA, TPM, DICE,
Confidential Containers, etc.).

Without profiles, every ecosystem would have to shoehorn its extensions into
the base CoRIM format, making it hard to keep things clean and interoperable.
A profile lets you say: "this CoRIM is tailored for the X ecosystem; a
Verifier must understand X to use it."

**What a profile defines:**
- Additional fields and their data types (e.g. new `measurement-values-map` keys).
- Which triples/claims are mandatory vs. optional.
- Restrictions on existing CoRIM fields (e.g. "this profile only allows Arm
  attestation keys").
- Semantics of new fields (what does a "Platform Lifecycle" claim mean in PSA?).

---

## 2. Profile identifiers: URI or OID

A profile is identified by **exactly one of two forms** on the wire:

| Form | Syntax | Example | Reference |
|------|--------|---------|-----------|
| **Absolute URI** | RFC 3986 text string | `"http://arm.com/psa/iot/1"` | RFC 3986 |
| **OID (CBOR tag 111)** | DER-encoded OID wrapped in CBOR tag 111 | `111(h'2A864886F70D...')` | [RFC 9090](https://www.rfc-editor.org/rfc/rfc9090) |

When you encode a CoRIM:
- If the profile is a URI, store it as a **text string**.
- If the profile is an OID, store it as a CBOR **byte string** tagged with
  tag 111 (the byte string is the DER-encoded absolute OID).

A Verifier that sees either form must recognize the profile by its identifier
and load the corresponding extension rules.

---

## 3. Where the profile field appears

The `profile` field appears in the **unsigned-corim-map** (the base CoRIM envelope)
under **CBOR key 3**.

Here is a JSON representation of a CoRIM with a profile:

```json
{
  "id": "my-supplier.com/corim/v1",
  "tags": [
    ...
  ],
  "profile": "http://arm.com/cca/ssd/1"
}
```

In CBOR diagnostic notation (the wire format):

```
501( {
    0: "my-supplier.com/corim/v1",  ← id (key 0)
    1: [ … ],                        ← tags (key 1)
    3: "http://arm.com/cca/ssd/1"    ← profile (key 3)
} )
```

**Important:** The profile field is at the *CoRIM level*, not inside individual
CoMIDs. The entire envelope is either for one profile or none.

---

## 4. Profile-scoped extensions: where they live

When a profile defines new fields, they are typically added to the **CoMID's
triples' `measurement-values-map`** under profile-scoped CBOR integer keys.
A CoMID's `measurement-values-map` lives inside each measurement entry's
`value` slot (per draft §5.1.4.1.4).

Example: the Arm PSA profile might define that a measurement's `value` map
can include a new field under key `-75000` for a "PSA-specific claim type X"
(numbers shown are illustrative):

```
506( {                      ← CoMID, tag 506
    1: { … },               ← tag-identity
    4: {                    ← triples-map (key 4)
        0: [ {              ← reference-triples (key 0)
            0: { … },       ← environment
            1: [ {          ← measurements
                0: { … },   ← mkey
                1: {        ← mval (the measurement-values-map)
                    2: [ … ],     ← digests       (base-spec key)
                    -75000: { … } ← profile-scoped extension (negative key)
                }
            } ]
        } ]
    }
} )
```

Profile-scoped extension points are carved out by the draft via negative
integer keys; only keys that are explicitly declared by a registered
profile may appear. This keeps the base CoRIM namespace clean.

---

## 5. Example profile identifiers

These are profiles that exist or are under development:

| Profile identifier | Ecosystem | Purpose |
|---|---|---|
| `http://arm.com/psa/iot/1` | Arm PSA (Platform Security Architecture) | Narrowed CoRIM for Arm PSA devices (IoT profile, version 1) |
| `http://arm.com/cca/ssd/1` | Arm CCA (Confidential Compute Architecture) | Arm CCA Server System-level Device profile |
| `tag:github.com,2023:veraison/profiles/tpm-dice` | TPM / DICE | TPM-DICE integration (experimental, Veraison) |

Real-world profiles are usually assigned by their ecosystem owner (Arm, Trusted
Computing Group, etc.) and documented in a spec.

---

## 6. Verifier behavior for unknown profiles

When a Verifier receives a CoRIM with a profile it does **not** recognize or
support, the required behavior per the draft is:

**REJECT the CoRIM.**

This is the **primary safety mechanism** against accidentally mis-applying an
endorsement from one ecosystem to another. For example:
- A Verifier built for Arm PSA should reject a TPM-DICE CoRIM.
- A Verifier without CCA support should reject an Arm CCA CoRIM.

There is no "graceful downgrade" or "ignore extensions" mode. If you don't
understand the profile, you can't safely interpret the CoRIM, so you refuse it.

---

## 7. Typical profile design workflow

Ecosystem designers follow roughly this pattern:

1. **Define a profile identifier** (e.g. `http://arm.com/psa/iot/1`).
2. **Define new CoMID extensions** — fields added under profile-scoped keys
   (e.g. key `-400` for a PSA-specific claim).
3. **Specify mandatory/optional triples** — which measurements must a CoMID
   include for this profile?
4. **Publish a specification** — a standards document or technical report that
   describes the profile so Verifier implementations can recognize and handle it.
5. **Register the profile** — submit the identifier to the appropriate registry
   (IANA, ecosystem authority, etc.) so it is widely known.

---

## 8. Short JSON example: unsigned CoRIM with profile

Here is a minimal unsigned CoRIM with a profile set, using the veraison
JSON binding:

```json
{
  "corim-id": "example.com/psa-firmware/v3",
  "profile":  "http://arm.com/psa/iot/1",
  "tags": [ "<base64 of tag(506)-wrapped CoMID CBOR>" ]
}
```

The `tags` array is the veraison-JSON view; in the CBOR wire form each
element is literally `506(bstr)` — a CoMID encoded to CBOR and wrapped
with tag 506. When wrapped in CBOR the whole thing looks like:

```
501( {
    0: "example.com/psa-firmware/v3",    ← id (key 0)
    1: [ 506( << comid-map-bytes >> ) ], ← tags (key 1)
    3: "http://arm.com/psa/iot/1"         ← profile (key 3)
} )
```

The inner `<< comid-map-bytes >>` is itself a CBOR-encoded `concise-mid-tag`
(a CoMID as described in lessons 03–08) serialized to bytes.

---

## 9. Further reading

- [draft-ietf-rats-corim — Profile](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
  Section on profile field and IANA considerations.
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334) —
  broader context for attestation and trust models.
- [RFC 3986 — Uniform Resource Identifier (URI): Generic Syntax](https://www.rfc-editor.org/rfc/rfc3986) —
  URI syntax.
- [RFC 9090 — CBOR Tags for Object Identifiers](https://www.rfc-editor.org/rfc/rfc9090) —
  CBOR tag 111 for OID encoding.
