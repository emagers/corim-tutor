# CBOR & COSE quick reference (companion to lesson `02-cbor-cose`)

This page collects every tag number, header label and "magic integer"
you need to solve lesson 02, with a short note on where each one comes
from in the specs.

---

## 1. CBOR major types

CBOR encodes every value with a 1-byte header. The top **3 bits** of
that byte are the **major type** (0–7) and say what KIND of value
follows; the bottom 5 bits encode a small integer or a length. Major
type is just a category label — it is **not** the same thing as a
"tag".

| Major type | Binary (top 3 bits) | Meaning                                      | Example                          |
|-----------:|---------------------|----------------------------------------------|----------------------------------|
| 0          | `000`               | Unsigned integer                             | `42`                             |
| 1          | `001`               | Negative integer                             | `-1`                             |
| 2          | `010`               | Byte string                                  | `h'deadbeef'`                    |
| 3          | `011`               | Text string (UTF-8)                          | `"hello"`                        |
| 4          | `100`               | Array                                        | `[1, 2, 3]`                      |
| 5          | `101`               | Map                                          | `{1: "a", 2: "b"}`               |
| **6**      | `110`               | **Tagged value** — a numeric tag + inner value | `37(h'…uuid bytes…')`          |
| 7          | `111`               | Floats, `true`/`false`/`null`/`undefined`    | `3.14`, `false`                  |

**Major type 6 is the one CoRIM leans on heavily.** It attaches a
numeric **tag** to an inner value to say "this isn't just bytes, it's a
UUID" / "this isn't just a map, it's a CoRIM". The number in
parentheses in the CBOR diagnostic notation — e.g. `37(…)` or
`501(…)` — **is the tag ID**.

Reference: [RFC 8949 §3](https://www.rfc-editor.org/rfc/rfc8949#section-3).

---

## 2. CBOR tag IDs used by / around CoRIM

A **tag ID** (also called a tag number) is a non-negative integer
registered with IANA that labels a CBOR value with extra semantics.
You can see them in diagnostic notation as the number right before the
`(…)`.

### Generic tags

| Tag | Wraps | Meaning | Reference |
|----:|-------|---------|-----------|
| 0   | text string  | Standard date/time (RFC 3339) | RFC 8949 §3.4.1 |
| 1   | integer/float | Epoch-based date/time         | RFC 8949 §3.4.2 |
| 32  | text string  | URI                          | RFC 8949 §3.4.5.3 |
| **37** | byte string | **UUID (RFC 4122)**         | [IANA cbor-tags](https://www.iana.org/assignments/cbor-tags/) |
| 111 | byte string  | OID (DER-encoded absolute OID) | [RFC 9090](https://www.rfc-editor.org/rfc/rfc9090) |

### COSE tags (RFC 9052)

| Tag | Structure           | What it wraps                         |
|----:|---------------------|----------------------------------------|
| 16  | `COSE_Encrypt0`     | Single-recipient AEAD                  |
| 17  | `COSE_Mac0`         | Single-recipient MAC                   |
| **18** | `COSE_Sign1`     | **Single-signer signed payload** — this is what wraps a signed CoRIM |
| 96  | `COSE_Encrypt`      | Multi-recipient AEAD                   |
| 97  | `COSE_Mac`          | Multi-recipient MAC                    |
| 98  | `COSE_Sign`         | Multi-signer signed payload            |

### CoRIM tag block (501–508)

Reserved by draft-ietf-rats-corim. These are the numbers you'll see as
`501(…)`, `506(…)`, `508(…)` in `cocli corim display` output.

| Tag | Name                | Carries                                                   |
|----:|---------------------|-----------------------------------------------------------|
| **501** | `unsigned-corim-map` | A CoRIM envelope — the bag of CoMIDs / CoSWIDs / CoTLs. This is the payload either standing alone (unsigned) or inside a COSE_Sign1 (signed). |
| 502 | *(not used)*         | Removed from the current draft (earlier drafts used 502 for "signed-corim"; the signed form is now identified solely by the outer tag-18 COSE_Sign1 wrapper). |
| 503 | *(reserved)*         | —                                                         |
| 504 | *(reserved)*         | —                                                         |
| **505** | `concise-swid-tag` | **A CoSWID** (RFC 9393)                                 |
| **506** | `concise-mid-tag`  | **A CoMID**                                             |
| 507 | *(reserved)*         | —                                                         |
| **508** | `concise-tl-tag`  | **A CoTL (Concise Tag-List)** — an index listing the tag-ids of the CoMIDs/CoSWIDs that belong together as a release bundle. *Not* CoTS — CoTS is a separate draft. |

> Note: earlier drafts (and some older tooling) used 500 = unsigned-corim
> and 502 = signed-corim. The current draft consolidates on **501** for
> the payload in both signed and unsigned forms, and reuses the standard
> **COSE_Sign1 tag 18** for the signed wrapper.

Reference: draft-ietf-rats-corim §"IANA Considerations — CBOR tags".

---

## 3. COSE common header parameter labels (RFC 9052 §3.1, Table 2)

Inside a COSE_Sign1 the protected-header map is a CBOR map whose keys
are **small integers** (not strings), because CBOR loves compactness.
Strings like `"alg"` are just mnemonics for humans; the wire carries the
number.

| Label (integer) | Name           | Value type            | Notes                       |
|----------------:|----------------|-----------------------|-----------------------------|
| **1**           | `alg`          | int / tstr            | Signing/encryption algorithm (e.g. `-7` = ES256) |
| 2               | `crit`         | [+ label]             | Critical headers                                 |
| 3               | `content type` | tstr / uint           | e.g. `"application/rim+cbor"`                    |
| **4**           | `kid`          | bstr                  | Key identifier                                   |
| 5               | `IV`           | bstr                  | Initialization vector                            |
| 6               | `Partial IV`   | bstr                  |                                                  |
| 7               | `counter signature` | COSE_Signature / array | Counter-signatures                        |

**CoRIM-specific header parameters** (defined in the CoRIM draft, not RFC 9052):

| Label (integer) | Name           | Value type    | Notes                                   |
|----------------:|----------------|---------------|-----------------------------------------|
| **8**           | `corim-meta`   | bstr of CBOR  | Signer info + validity, carried in the protected header |
| **15**          | `CWT-Claims`   | CWT Claims Set (RFC 9597) | Alternative to `corim-meta` — use `iss` (1), `sub` (2), `nbf` (5), `exp` (4) to carry the same signer / validity info via standard CWT claims. A signed CoRIM MUST use either `corim-meta` or `CWT-Claims`. |

---

## 4. COSE `alg` algorithm integers (RFC 9053)

These are the values you put *under* label `1` (`alg`) above.

| alg int | Name      | Algorithm            |
|--------:|-----------|----------------------|
| -7      | ES256     | ECDSA w/ SHA-256 (P-256)  |
| -35     | ES384     | ECDSA w/ SHA-384 (P-384)  |
| -36     | ES512     | ECDSA w/ SHA-512 (P-521)  |
| -8      | EdDSA     | Edwards-curve DSA    |
| -37     | PS256     | RSASSA-PSS w/ SHA-256 |
| -257    | RS256     | RSASSA-PKCS1-v1_5 w/ SHA-256 |

---

## 5. Putting it all together — shape of a signed CoRIM

```
18( COSE_Sign1 = [                     ← CBOR tag 18 = COSE_Sign1
    protected   = << {
        1:  -7,                         ← alg = ES256
        3:  "application/rim+cbor",     ← content-type
        4:  h'…kid…',                   ← kid
        8:  << corim-meta >>            ← CoRIM signer/validity
    } >>,
    unprotected = {},
    payload     = << 501( {              ← tag 501 = unsigned-corim-map
        0: "example.com/my-corim-v1",   ← id
        1: [                             ← tags (array of CBOR byte strings)
             << 506( comid-map ) >>,    ← tag 506 = CoMID
             << 506( comid-map ) >>,
             << 505( coswid-map ) >>,   ← tag 505 = CoSWID
           ],
        3: "http://arm.com/profiles/psa-iot/1" ← profile (URI or OID)
    } ) >>,
    signature   = h'…ecdsa signature…'
])
```

Each `<< … >>` is a **bstr-wrapped CBOR** encoding (bytes on the wire,
parsed as CBOR).

---

## 6. Further reading

- [RFC 8949 — Concise Binary Object Representation (CBOR)](https://www.rfc-editor.org/rfc/rfc8949)
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
- [RFC 9053 — COSE: Initial Algorithms](https://www.rfc-editor.org/rfc/rfc9053)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
- [RFC 9393 — Concise Software Identification (CoSWID) Tags](https://www.rfc-editor.org/rfc/rfc9393)
- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [IANA CBOR Tags registry](https://www.iana.org/assignments/cbor-tags/cbor-tags.xhtml)
