# Capstone — putting it all together (companion to capstone lesson)

The capstone integrates **every concept** from lessons 01–11 into one complete,
signed CoRIM for a fictional device. This page maps each field in the
`device.json` scaffold to the concepts you've learned, and provides a worked
example.

---

## 1. Concept map

| Concept | Lesson | Relevant `device.json` field |
|---------|--------|-------------------------------|
| CoMID reference-triple | [Lesson 05](05-reference-triple.md) | `class_oid`, `reference_digests` |
| CoMID endorsed-triple | [Lesson 06](06-endorsement-triple.md) | `endorsed_min_svn` |
| CoMID attester-verification-keys | [Lesson 07](07-attest-key-triple.md) | `verification_key_pem`, `instance_ueid` |
| CoRIM envelope | [Lesson 10](10-corim-wrapper.md) | `corim_id`, `profile` |
| CoRIM entities (manifest-creator / manifest-signer) | [Lesson 10](10-corim-wrapper.md) | `vendor` (as entity name), `signer_name` |
| Validity window | [Lesson 10](10-corim-wrapper.md) | Implicit: 1 year from now |
| COSE_Sign1 signing | [Lesson 11](11-cose-sign.md) | `signer_name`, `signer_uri` |

---

## 2. `device.json` field-by-field guide

The scaffold is:

```json
{
  "corim_id": "TODO",
  "profile":  "http://example.com/profiles/roadrunner/v2",

  "vendor":  "TODO",
  "model":   "TODO",
  "class_oid": "1.3.6.1.4.1.99999.2",
  "instance_ueid": "At6tvu/erQ==",

  "reference_digests": [
    "sha-256;TODO-base64-32bytes",
    "sha-256;TODO-base64-32bytes"
  ],
  "endorsed_min_svn": 0,
  "verification_key_pem": "-----BEGIN PUBLIC KEY-----\n…\n-----END PUBLIC KEY-----",

  "signer_name": "TODO",
  "signer_uri":  "https://acme.example/signer"
}
```

### `corim_id` (string, required)
Unique identifier for this manifest. Examples:
- `"example.com/acme-roadrunner/v2"`
- `"https://devices.acme.example/roadrunner/2.0"`

Any stable URI-like string.

### `profile` (string, provided)
Already filled: `"http://example.com/profiles/roadrunner/v2"`. This declares
which profile (constraints, expectations) the CoRIM follows.

### `vendor` (string, required)
Manufacturer name. Used in two places:
- As the `entity.name` in the CoMID (who created the module identity)
- As the `class.vendor` in the reference-triple environment

Example: `"ACME Inc."` or `"Secure Boot Authority"`

### `model` (string, required)
Product model name. Used as `class.model` in the reference-triple environment.

Example: `"RoadRunner 2.0"` or `"MCU-A53-v2"`

### `class_oid` (string, provided)
Already filled: `"1.3.6.1.4.1.99999.2"`. This is an **OID** (Object Identifier)
that uniquely identifies the device class. Used as the CoMID environment's
`class.id`.

### `instance_ueid` (string, provided)
Already filled: `"At6tvu/erQ=="` (7 bytes: a minimal RAND-type UEID). A
**UEID** (Universal Entity IDentifier, RFC 9711 §4.2.1) — base64-encoded
raw bytes that uniquely identify a **single device instance**. Valid UEIDs
are **7 to 33 bytes**; the **first byte is a type tag** (e.g. `0x02` =
RAND, `0x03` = EUI, `0x04` = IMEI). Used in the attester-verification-keys
triple.

### `reference_digests` (array of strings, required, ≥2)
At least **two** real SHA-256 digests in `"sha-256;base64"` format. These
represent the bootloader, OS kernel, or other firmware components.

Each digest is structured as:
- **Algorithm prefix:** `sha-256`, `sha-384`, `sha-512`
- **Semicolon:** `;`
- **Base64-encoded hash:** 32 bytes (for SHA-256) in base64 = ~44 characters

Valid format examples:
```
sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw=
sha-256;AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
```

These become the `measurements[].value.digests` in the reference-triple.

### `endorsed_min_svn` (integer, required, ≥1)
The **minimum Security Version Number** (SVN) for endorsed (trusted) measurements.
Must be ≥ 1 (lesson requirement). Used in the endorsed-triple's `measurements[].min-svn`.

Example: `1`, `5`, `10`

### `verification_key_pem` (string, provided)
Already filled: a P-256 ECDSA public key in **PEM format** (base64-encoded X.509
SubjectPublicKeyInfo). Used in the attester-verification-keys triple to bind a
cryptographic key to the device instance.

Format:
```
-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEW1Bv…(base64 bytes)…==
-----END PUBLIC KEY-----
```

### `signer_name` (string, required)
The party that **signs the manifest** (the RVP or authority) — this is
the `manifest-signer` role in CoRIM entity terms (veraison JSON:
`manifestSigner`). Examples:
- `"ACME Secure Boot Authority"`
- `"Veraison Endorsement Service"`

This becomes the CoRIM Meta `signer.name`.

### `signer_uri` (string, provided)
Already filled: `"https://acme.example/signer"`. The URI identifying the signer.
Becomes the CoRIM Meta `signer.uri`.

---

## 3. Filling in `device.json` yourself

Use the field-by-field reference in §2 to produce a `device.json` that
satisfies **every** constraint the checker enforces. Things to take care of
on your own:

- `corim_id` — any stable identifier (URL, URN, or plain string) other than
  `"TODO"`.
- `vendor` / `model` — real-looking strings (not `"TODO"`), because they feed
  the CoMID entity and class.
- `class_oid` — any valid dotted-OID (the starter value is fine, but feel free
  to mint your own under a private-enterprise arc).
- `instance_ueid` — base64 of a **7–33-byte** UEID whose first byte is a
  valid UEID type tag (RFC 9711 §4.2.1). The scaffold supplies a valid
  default; replace it with your own to prove you know the format.
- `reference_digests` — **two or more** real 32-byte base64-encoded SHA-256
  values in the `sha-256;<base64>` form.
- `endorsed_min_svn` — any integer `≥ 1`.
- `verification_key_pem` — a real PEM-encoded public key (the starter value
  parses successfully; swap it for a fresh one you generate with `openssl
  ecparam -name prime256v1 -genkey -noout | openssl ec -pubout` to make it
  yours).
- `signer_name` — descriptive, non-`TODO` string.

If all checks pass, the tool emits `capstone-signed.cbor` which `cocli corim
display` should render without errors.

---

## 4. What the tool does when you `check`

When you run `corim-tutor check capstone <dir>`, the tool:

1. **Loads** `device.json` and validates every field
2. **Builds a CoMID:**
   - `tag-identity` = `corim_id` + version 0
   - `entities` = one with name = `vendor`, role = tagCreator + creator
   - **Reference-triple:**
     - `environment.class` = OID `class_oid`, vendor, model
     - `measurements[]` = each digest from `reference_digests`
   - **Endorsed-triple:**
     - `environment.class` = same (OID, vendor, model)
     - `measurements[].min-svn` = `endorsed_min_svn`
   - **Attester-verification-keys triple:**
     - `environment.instance` = UEID `instance_ueid`
     - `verif-keys` = parsed from `verification_key_pem` (P-256 key)
3. **Validates** CoMID structure (`CoMID.Valid()`)
4. **Builds an UnsignedCorim:**
   - `corim-id` = `corim_id`
   - `profile` = provided profile
   - `rim-validity.not-after` = 1 year from now
   - `entities` = one with role manifestCreator
   - `tags` = [the CoMID]
5. **Validates** UnsignedCorim structure
6. **Generates a fresh P-256 key pair**
7. **Signs** with COSE_Sign1 (ES256):
   - Protected headers: alg=-7, content-type, kid, corim-meta
   - Meta signer = `signer_name`, `signer_uri`
   - Meta validity = 1 year
8. **Verifies round-trip:**
   - Parses signed CBOR back
   - Checks Meta matches
   - Verifies signature
9. **Writes outputs:**
   - `capstone-signed.cbor` — the signed CoRIM (binary CBOR)
10. **Reports success** with next steps

---

## 5. Verifying the output

After `check` passes, inspect your signed CoRIM:

```bash
go install github.com/veraison/corim/cocli@latest
cocli corim display --file capstone-signed.cbor
```

You'll see the full structure: outer tag 18 (COSE_Sign1), protected headers,
the unsigned-corim payload (tag 501), and the nested CoMID (tag 506).

---

## 6. Round-trip validation checklist

Before you submit, ensure:

- [ ] `corim_id` is a non-empty, non-TODO string
- [ ] `vendor` and `model` are descriptive (you'd recognize the device)
- [ ] `reference_digests` has ≥2 entries, each matching `sha-256;base64-string`
- [ ] `endorsed_min_svn >= 1`
- [ ] `signer_name` is descriptive and non-TODO
- [ ] `class_oid` follows dotted-decimal OID format (provided)
- [ ] `instance_ueid` is provided (non-empty base64)
- [ ] `verification_key_pem` is provided (valid PEM format)
- [ ] JSON is syntactically valid (no trailing commas, proper quotes)

---

## 7. What happened: building flow

```
device.json (learner input)
    ↓
Parse & validate fields
    ↓
Build CoMID:
  - Reference-triple (class + digests)
  - Endorsed-triple (class + min-svn)
  - Attester-keys triple (instance + key)
    ↓
Serialize CoMID → CBOR tag 506
    ↓
Build UnsignedCorim:
  - ID, profile, validity (1 year)
  - Entity (manifestCreator)
  - Add CoMID to tags[]
    ↓
Serialize → tag 501 bytes
    ↓
Generate ES256 keypair
    ↓
Sign with COSE_Sign1:
  - Protected headers (alg, content-type, kid, corim-meta)
  - Payload = unsigned-corim CBOR
  - Signature = ECDSA(payload, privkey)
    ↓
Encode tag 18(…)
    ↓
Write capstone-signed.cbor
    ↓
Verify round-trip:
  - Parse tag 18
  - Verify signature
  - Parse tag 501
  - Iterate tags[]
    ↓
✓ Success
```

---

## 8. Next steps

**You've built a real signed CoRIM.** The next thing to explore:

- Use `cocli corim display` to inspect the CBOR structure
- Try modifying values and re-building (e.g., different min-svn)
- Experiment with multiple CoMIDs in the `tags` array
- Explore the `tooling` command for device verification workflows

---

## 9. Further reading

- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
- [RFC 9053 — COSE: Initial Algorithms](https://www.rfc-editor.org/rfc/rfc9053)
- [RFC 8949 — Concise Binary Object Representation (CBOR)](https://www.rfc-editor.org/rfc/rfc8949)
