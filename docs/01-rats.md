# RATS architecture & artifacts (companion to lesson `01-rats`)

This page breaks down the four RATS roles and how Evidence, Reference Values,
Endorsements, and Attestation Results flow between them. It explains what CoRIM
carries and where it fits in the big picture.

---

## 1. The four RATS roles and the attestation flow

[RFC 9334](https://www.rfc-editor.org/rfc/rfc9334) defines Remote ATtestation
procedureS (RATS) as a way to assess whether a device is trustworthy by
examining signed claims about its current state.

The four principal roles:

| Role          | Job | Produces | Consumes |
|---------------|-----|----------|----------|
| **Attester**  | Measures itself at run-time. | Evidence | — |
| **Verifier**  | Appraises Evidence by comparing it against Reference Values & Endorsements. | Attestation Result | Evidence, Reference Values, Endorsements |
| **Relying Party** | Makes a trust/access decision based on the Attestation Result. | Policy decisions | Attestation Result |
| **Endorser / Reference Value Provider** | Supplies the "golden" values and augmentations. | Reference Values, Endorsements | — |

**Visual flow:**

```
┌─────────┐                                   ┌──────────────┐
│Attester │──  Evidence  ──────────────────→  │  Verifier    │
└─────────┘                                   │              │
                                              │ compares &   │
                            ┌────────────────→│ appraises    │
                            │   Reference     │              │
                            │   Values        └──────────────┘
                            │                        │
                            │   ┌────────────────────→  Attestation
                            │   │  Result
            ┌───────────────┴───┤
            │   Endorsements    │
            │                   │
      ┌─────┴───────┐     ┌─────┴─────────┐
      │  Endorser   │     │ Relying Party │
      │  / RVP      │     │               │
      │  (CoRIM!)   │     │ makes policy  │
      └─────────────┘     │ decision      │
                          └───────────────┘
```

---

## 2. The four RATS artifacts

| Artifact | Produced by | Consumed by | Purpose | Typical content |
|----------|-------------|-------------|---------|---|
| **Evidence** | Attester | Verifier | Signed claims about the device's actual current state (what was measured). | "My bootloader image is SHA-256 0xabc… and I booted with PCR-7=0xdef…" |
| **Reference Values** | Endorser / RVP | Verifier | The "expected" or "golden" values that a device *should* have. Used as the comparison baseline. | "Legitimate bootloader for Model X SHA-256 is 0xabc…" |
| **Endorsements** | Endorser / RVP | Verifier | Supplier claims that *augment* Evidence (e.g. "this instance's attestation key is certified"). Often includes key material. | "This device's key 0x123abc is signed by our CA cert 0xdef456" |
| **Attestation Result** | Verifier | Relying Party | The Verifier's appraisal verdict: "I compared Evidence against Reference Values + Endorsements and here is my assessment." | "Device passes policy check: reference values match, endorsements are valid. Trustworthiness: high." |

**Key distinction:**
- **Evidence** is *dynamic* — measured at run-time by the Attester.
- **Reference Values** and **Endorsements** are *static* or slow-changing — shipped out-of-band (e.g. via CoRIM).
- **Attestation Result** is the Verifier's *opinion* after comparison.

---

## 3. CoRIM's role: the Endorser/RVP transport

CoRIM is the **format** and **delivery mechanism** for Reference Values and
Endorsements. It lives in the Endorser / RVP position: it packages up the
golden values and endorsements that a Verifier needs to appraise Evidence.

A CoRIM is an envelope (CBOR map, optionally signed with COSE_Sign1) that
contains one or more tagged documents:

| Document | CBOR Tag | Purpose | What it describes |
|----------|----------|---------|---|
| **CoMID** | 506 | Concise Module Identifier | A module (firmware, hardware, etc.) with measurement triples: (measurement-type, measurement-value, reference-value). The core unit of reference values. |
| **CoSWID** | 505 | Concise Software Identifier | Software inventory — compatible with RFC 9393. Describes packages, versions, and provenance. |
| **CoTL** | 508 | Concise Tag-List | A list of tag-ids (CoMIDs / CoSWIDs) that belong together as a release bundle, so a Verifier can tell when it has the full set. |

> Note: **CoTS** (Concise Trust-anchor Store) is a *separate, forthcoming*
> draft (`draft-ietf-rats-cots`). It is **not** one of the documents carried
> by the base CoRIM envelope. Earlier CoRIM drafts conflated the two;
> the current draft reserves tag 508 for CoTL.

All three are wrapped as CBOR byte strings and placed in the CoRIM's `tags`
array (a CBOR array of tagged byte strings). A CoRIM may contain zero or more
of each type.

---

## 4. CoRIM envelope structure (unsigned)

When unsigned, a CoRIM is a CBOR map (major type 5) tagged with CBOR tag **501**:

```
501( {                             ← tag 501 = unsigned-corim-map
    0: "my-vendor.com/corim/v1",   ← id (string or UUID)
    1: [                           ← tags (array of tagged documents)
        506( << … comid bytes … >> ),   ← a CoMID
        506( << … comid bytes … >> ),
        505( << … coswid bytes … >> ),  ← a CoSWID
        508( << … cotl  bytes … >> ),   ← a CoTL
    ],
    2: [ … ],                      ← dependent-rims (optional, array)
    3: "http://arm.com/profiles/psa-iot/1" ← profile (optional, URI or OID)
} )
```

---

## 5. CoRIM envelope structure (signed)

When signed, the entire unsigned CoRIM is placed inside a COSE_Sign1 (CBOR tag 18):

```
18( COSE_Sign1 = [
    protected   = << { … algorithm, kid, corim-meta … } >>,
    unprotected = { … },
    payload     = << 501( { … unsigned-corim-map fields … } ) >>,
    signature   = h'…'
] )
```

The payload is the **same** tag(501) unsigned-corim-map. The current draft
has removed any separate "signed-corim" tag number — the signed form is
identified by the outer COSE_Sign1 (tag 18) wrapper, while the inner
payload is always tag 501. (Earlier drafts used 500 for unsigned and 502
for signed; those tag numbers are gone.)

---

## 6. Where you are in the bigger picture

As a CoRIM learner, you are learning how to **author and interpret** a CoRIM —
the artifact that a supplier creates and ships to a Verifier so the Verifier
has the Reference Values and Endorsements it needs.

In a real attestation flow:
1. **Device (Attester)** runs an attestation service, collects measurements, and
   signs Evidence.
2. **Device** sends Evidence to the Verifier.
3. **Supplier (Endorser)** has already sent a CoRIM to the Verifier (via update, or
   downloaded at registration time).
4. **Verifier** loads CoRIM from storage, extracts Reference Values and Endorsements,
   then compares Evidence against them.
5. **Verifier** issues an Attestation Result to the Relying Party.
6. **Relying Party** reads the Result and decides whether to trust the device.

You don't directly write Evidence (that's the Attester's job) or Attestation
Results (that's the Verifier's job). You *are* learning to construct CoRIMs —
the Endorser's artifact.

---

## 7. Further reading

- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334) —
  the authoritative RATS vocabulary and roles.
- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/) —
  CoRIM specification.
- [RFC 9393 — Concise Software Identification (CoSWID) Tags](https://www.rfc-editor.org/rfc/rfc9393) —
  CoSWID spec for software inventory.
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052) —
  COSE_Sign1 used to sign CoRIM.
