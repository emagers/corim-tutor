# COSE_Sign1 — signing a CoRIM (companion to lesson 11)

A **signed CoRIM** is an unsigned-corim-map (tag 501) wrapped in a COSE_Sign1
(tag 18) structure. The signing process:

1. **Pack** the unsigned CoRIM into CBOR bytes
2. **Sign** with ECDSA (P-256) or another algorithm
3. **Embed** signer metadata (name, URI, validity) in a protected header
4. **Wire format**: CBOR tag 18 → COSE_Sign1 → [protected, unprotected, payload, signature]

---

## 1. Outer structure: COSE_Sign1 (tag 18)

```
18( [
  protected,      ← CBOR byte string: map with headers
  unprotected,    ← map: unprotected headers (usually empty for CoRIM)
  payload,        ← byte string: the unsigned-corim-cbor
  signature       ← byte string: the ECDSA signature
] )
```

When displayed with `cocli corim display --file signed-corim.cbor`, you see
the whole nested structure unwrapped.

---

## 2. Protected headers (inside the protected byte string)

The **protected** header is a CBOR map **encoded as bytes**. Its **integer keys**
carry the signing metadata:

| Label (int) | Name | Value | Required? | Notes |
|-------------|------|-------|-----------|-------|
| **1** | `alg` | integer | **Yes (mandatory)** | Algorithm: `-7` (ES256), `-35` (ES384), `-8` (EdDSA) |
| **3** | `content-type` | string | Recommended | Typically `"application/rim+cbor"` |
| **4** | `kid` | byte string | Recommended | Key identifier (usually SHA-256 hash of the public key) |
| **8** | `corim-meta` | byte string (CBOR) | One of 8 **or** 15 | Signer identity and validity window (CoRIM-specific) |
| **15** | `CWT-Claims` | CWT Claims Set | One of 8 **or** 15 | Alternative to `corim-meta` — standard RFC 9597 CWT claims (`iss`=1, `sub`=2, `nbf`=5, `exp`=4) |

A signed CoRIM MUST carry the signer identity and validity window via
**either** `corim-meta` (label 8) **or** `CWT-Claims` (label 15). The
veraison library used by these lessons uses `corim-meta`.

---

## 3. Unprotected headers

For CoRIM, the `unprotected` map is typically **empty** `{}`. (Future extensions
may use it.)

---

## 4. CoRIM-meta header (label 8) — signer and validity

The `corim-meta` header carries a CBOR-encoded **Meta** structure. When decoded,
it contains:

```json
{
  "signer": {
    "name": "ACME Signer",
    "uri": "https://signer.acme.example"
  },
  "validity": {
    "not-before": "2026-01-17T00:00:00Z",
    "not-after": "2027-01-17T00:00:00Z"
  }
}
```

**Important distinction:** The **Meta signer** is the party that **signed the CoRIM
manifest** (equivalent to the `manifest-signer` role). The **CoMID entities**
(with `tag-creator` role) describe who **created the hardware/module identity**.
They may be different parties.

---

## 5. Algorithms (alg integer values)

When you set header label 1 (`alg`), use one of these signed-integer values:

| Value | Algorithm | Curve/Strength | Notes |
|-------|-----------|-----------------|-------|
| `-7` | ES256 | P-256 / SHA-256 | ECDSA, 256-bit elliptic curve (most common for CoRIM) |
| `-35` | ES384 | P-384 / SHA-384 | ECDSA, 384-bit elliptic curve (higher security) |
| `-36` | ES512 | P-521 / SHA-512 | ECDSA, 521-bit elliptic curve (highest ECDSA strength) |
| `-8` | EdDSA | Ed25519 or Ed448 | Edwards-curve DSA (modern, constant-time) |
| `-37` | PS256 | RSA / SHA-256 | RSA-PSS (if RSA is preferred) |
| `-257` | RS256 | RSA / SHA-256 | RSASSA-PKCS#1 (legacy RSA) |

**Lesson 11 uses ES256 (value `-7`).**

---

## 6. Example `sign-config.json`

This is the shape lesson 11 expects. Fill in the `TODO` fields:

```json
{
  "signer_name": "ACME Signer",
  "signer_uri": "https://signer.acme.example",
  "not_before": "2026-01-17T00:00:00Z",
  "not_after": "2027-01-17T00:00:00Z"
}
```

- `signer_name`: Human/org name (e.g., "ACME RVP" or "Secure Boot Authority")
- `signer_uri`: URL identifying the signer (e.g., corporate domain)
- `not_before`, `not_after`: RFC 3339 timestamps. Example: `"2026-05-17T00:00:00Z"`

### What the tool checks:
- `signer_name` is set (non-empty, not `"TODO"`)
- `not_before` and `not_after` parse as RFC 3339 timestamps
- `not_after > not_before`
- Meta structure round-trips correctly
- Signature verifies with the generated public key

---

## 7. Verification sequence (what a Verifier does)

1. **Parse outer tag 18** → recognize COSE_Sign1
2. **Extract the 4-element array** → [protected, unprotected, payload, signature]
3. **Decode protected headers** → find label 1 (alg), label 4 (kid), label 8 (corim-meta)
4. **Decode corim-meta** → extract signer name, URI, and validity
5. **Look up public key** by `kid` (or by signer name/URI in a trust store)
6. **Verify the signature** cryptographically using the public key and algorithm
7. **Parse payload** as tag 501 (unsigned-corim) CBOR
8. **Iterate tags[]** array, dispatch each by CBOR tag (506=CoMID, 505=CoSWID, 508=CoTL)
9. **Validate triples** against reference values, endorsements, etc.

---

## 8. Tool outputs after signing

After `corim-tutor check 11-cose-sign`, you'll have:

| File | Contains |
|------|----------|
| `signed-corim.cbor` | The complete signed CoRIM (binary CBOR, tag 18) |
| `signing-pub.pem` | The public key (PEM format) used to verify the signature |

**Inspect the signed CoRIM:**

```bash
cocli corim display --file signed-corim.cbor
```

This renders the entire structure in diagnostic CBOR notation, showing all tags,
headers, and nested maps.

---

## 9. Full signed-corim structure (diagnostic notation)

```
18(                              ← COSE_Sign1 (tag 18)
  [
    protected = << {
      1:  -7,                    ← alg = ES256
      3:  "application/rim+cbor",
      4:  h'kid-bytes',
      8:  << {
            0: {
              0: "ACME Signer",   ← signer.name
              1: "https://…"      ← signer.uri
            },
            1: {
              0: "2026-01-17T…",  ← validity.not-before
              1: "2027-01-17T…"   ← validity.not-after
            }
          } >>
    } >>,
    unprotected = {},
    payload = << 501( {           ← tag 501 = unsigned-corim-map
      0: "example.com/corim/1",
      1: [ … tags … ],
      3: "http://…profile…"
    } ) >>,
    signature = h'ecdsasig-bytes'
  ]
)
```

The `<< … >>` notation means "CBOR-encoded as bytes".

---

## 10. Further reading

- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
- [RFC 9053 — COSE: Initial Algorithms](https://www.rfc-editor.org/rfc/rfc9053)
- [RFC 8949 — Concise Binary Object Representation (CBOR)](https://www.rfc-editor.org/rfc/rfc8949)
- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 3339 — Date and Time on the Internet: Timestamps](https://www.rfc-editor.org/rfc/rfc3339)
