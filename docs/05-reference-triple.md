# Reference triples — the golden values (companion to lesson `05-reference-triple`)

## TL;DR — Reference vs Endorsed at a glance

Reference and Endorsed triples use the **same CBOR shape** (environment + list
of measurements). What distinguishes them is **what the Verifier is supposed to
do with them**:

| | **Reference-triple** (this lesson) | **Endorsed-triple** (next lesson) |
|---|---|---|
| Mental model | "Here is the **golden value** I expect to see." | "Here is something the supplier **asserts to be true** about this device — trust it if the evidence is otherwise valid." |
| Primary consumer question | *"Does the Evidence MATCH this?"* | *"Once Evidence is accepted, which additional claims can the Verifier **add** to what it already knows?"* |
| Typical `mval` fields | `digests`, `version`, `raw-value`, `svn.exact-value` (ground-truth-like data) | `svn.min-value`, `flags`, `mac-addr`, `serial-number`, `ueid` (policy/identity claims) |
| Verifier failure mode on mismatch | **Reject** — Evidence is not the authorised build. | Either reject (policy violation) **or** the endorsement doesn't apply; depends on profile. |
| Who writes it? | OEM / firmware builder whose hashes you want to compare against. | Same or a different supplier making an additional signed claim (e.g. "this serial is provisioned in fleet X"). |
| Where in CoMID? | `triples.reference-values` (map key `0`) | `triples.endorsed-values` (map key `1`) |

Concrete example of the **same environment** with two different triples:

```json
// REFERENCE: "firmware at key=0 must have exactly this SHA-256."
{
  "environment": { "class": { "id": { "type":"oid", "value":"1.3.6.1.4.1.99999" } } },
  "measurements": [{
    "key":   { "type":"uint", "value":0 },
    "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] }
  }]
}

// ENDORSEMENT: "for the same device class, the supplier asserts SVN >= 3
//               and the device is configured."
{
  "environment": { "class": { "id": { "type":"oid", "value":"1.3.6.1.4.1.99999" } } },
  "measurements": [{
    "key":   { "type":"uint", "value":0 },
    "value": { "svn": {"type":"min-value","value":3}, "flags": {"is-secure": true} }
  }]
}
```

The Verifier uses the reference triple to **validate** Evidence, and the endorsement triple to **augment** an Attestation Result that has already passed reference comparison.

---

## 1. Structure of a reference-triple

```json
{
  "environment": {
    "class": {
      "id": {
        "type": "oid",
        "value": "1.3.6.1.4.1.99999"
      },
      "vendor": "ACME Ltd.",
      "model": "RoadRunner v2"
    }
  },
  "measurements": [
    {
      "key": { "type": "uint", "value": 0 },
      "value": {
        "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="],
        "svn": { "type": "exact-value", "value": 1 }
      }
    },
    {
      "key": { "type": "uint", "value": 1 },
      "value": {
        "digests": ["sha-256;dOj7CQf4eGbx0Aef5zQB+eISBdHhJKqGQrKECxvdMvU="]
      }
    }
  ]
}
```

Each triple contains:
- **environment:** The scope (class, instance, group).
- **measurements:** An array of (key, value) pairs describing the expected state.

---

## 2. Measurement keys (mkey)

Each measurement has a `key` that identifies *which* measurement this is (e.g.,
"primary firmware" vs "bootloader" vs "config data"). The key structure is:

```json
"key": {
  "type": "uint",
  "value": 0
}
```

### Key types

| Type | Value format | Notes |
|------|--------------|-------|
| `uint` | Non-negative integer (e.g., `0`, `1`, `2`) | Most common; simple enumeration |
| `oid` | Dotted-decimal string (e.g., `"1.3.6.1.4.1.1"`) | Manufacturer's measurement OID |
| `uuid` | UUIDv4 string | Measurement identified by UUID |
| `int` | Any integer (positive or negative) | Less common; signed integers |

For lesson 05, use `"type": "uint"` with sequential values (0, 1, 2, …).

---

## 3. Measurement values (mval)

The `value` object carries the actual measurement data. It has many optional
fields; here are the 90% cases:

### digest — Cryptographic hash of firmware/config

```json
"value": {
  "digests": [
    "sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw=",
    "sha-384;WqE7jXU3pQxRvZUfM5j4VGT3s3C5GW7Wv3J2Q5R6S7T8U9V0W1X2Y3Z4A5B6C="
  ]
}
```

**Digest format:** `"alg;base64"`
- `alg` is the hash algorithm (e.g., `sha-256`, `sha-384`, `sha-512`).
- `;` is a literal separator.
- `base64` is the base64 encoding of the raw binary digest bytes.

**Example:** A SHA-256 digest of 32 bytes encodes to 44 characters of base64
(plus optional `=` padding). The sample digest above is a real SHA-256 of 32
bytes in base64.

### svn — Security Version Number

```json
"value": {
  "svn": { "type": "exact-value", "value": 1 }
}
```

or

```json
"value": {
  "svn": { "type": "min-value", "value": 3 }
}
```

**exact-value:** Evidence SVN must equal this value.
**min-value:** Evidence SVN must be >= this value.

### version — Human-readable version

```json
"value": {
  "version": {
    "scheme": "semver",
    "value": "1.2.3"
  }
}
```

| scheme | Example value | Notes |
|--------|---------------|-------|
| `multipartnumeric` | `"1.2.3"` | Dotted numeric version (default in CoSWID / RFC 9393) |
| `multipartnumeric+suffix` | `"1.2.3-rc1"` | Dotted numeric + free-form suffix |
| `alphanumeric` | `"RevB"` | Free-form alphanumeric |
| `decimal` | `"42"` or `"3.14"` | Single decimal counter |
| `semver` | `"1.2.3-rc1+build.5"` | [Semantic Versioning 2.0.0](https://semver.org) |

These are the five values registered in [RFC 9393 §4.1](https://www.rfc-editor.org/rfc/rfc9393#section-4.1).

### flags — Boolean measurement properties

```json
"value": {
  "flags": {
    "is-secure": true,
    "is-debug": false,
    "is-configured": true,
    "is-recovery": false,
    "is-replay-protected": true,
    "is-integrity-protected": true
  }
}
```

All `flags` fields are optional booleans (or null). They describe the
operational state or capabilities of the device.

| Flag | Meaning |
|------|---------|
| `is-secure` | Device runs in a secure/trusted mode |
| `is-debug` | Debug features are enabled (usually bad) |
| `is-configured` | Device has been provisioned/configured |
| `is-recovery` | Device is in recovery/bootloader mode |
| `is-replay-protected` | Evidence includes replay protection (e.g., counter) |
| `is-integrity-protected` | Evidence is authenticated/signed |

### Other mval fields (reference)

| Field | Type | Notes |
|-------|------|-------|
| `raw-value` | base64 string | Opaque raw bytes (e.g., configuration blob) |
| `raw-value-mask` | base64 string | Bitmask for which bytes in raw-value to compare |
| `mac-addr` | string (hex) | MAC address (e.g., `"aa:bb:cc:dd:ee:ff"`) |
| `ip-addr` | string | IP address (IPv4 or IPv6) |
| `serial-number` | string | Device serial number |
| `ueid` | base64 string | Device UEID |
| `uuid` | string | Device UUID |

---

## 4. Complete worked example for lesson 05

Lesson 05 asks for exactly one reference-value with class.id.type="oid" and
TWO measurements, both with sha-256 digests, at least one with svn exact-value
>= 1. Here's the answer:

```json
{
  "tag-identity": { "id": "example.com/fw/1", "version": 0 },
  "entities": [{ "name": "ACME", "roles": ["tagCreator"] }],
  "triples": {
    "reference-values": [
      {
        "environment": {
          "class": {
            "id": {
              "type": "oid",
              "value": "1.3.6.1.4.1.99999"
            },
            "vendor": "ACME Ltd.",
            "model": "RoadRunner"
          }
        },
        "measurements": [
          {
            "key": { "type": "uint", "value": 0 },
            "value": {
              "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="],
              "svn": { "type": "exact-value", "value": 1 }
            }
          },
          {
            "key": { "type": "uint", "value": 1 },
            "value": {
              "digests": ["sha-256;dOj7CQf4eGbx0Aef5zQB+eISBdHhJKqGQrKECxvdMvU="]
            }
          }
        ]
      }
    ]
  }
}
```

**Why this works:**
- One reference-value (✓).
- Class id.type = "oid" (✓).
- Two measurements at keys 0 and 1 (✓).
- Both have sha-256 digests (✓).
- Measurement 0 has svn exact-value = 1 (✓).

---

## 5. How a Verifier uses reference-triples

1. Evidence arrives with measurements (e.g., SVN=7, digest=X).
2. Verifier looks up the reference-triples that match the Evidence's environment.
3. For each matching reference-triple:
   - Compare Evidence digest against Reference digest.
   - If digest matches, check SVN: is Evidence SVN >= min-svn (or == exact-value)?
   - If both match, **Accept**. If any mismatch, **Reject**.

**Key insight:** Evidence must match *one of* the reference-triples in the CoMID.
Multiple reference-values allow for flexibility (e.g., different OEMs, revisions).

---

## 6. Further reading

- [draft-ietf-rats-corim §5.1.4 — Measurement Values](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
- [RFC 9393 §4.1 — CoSWID version-scheme values](https://www.rfc-editor.org/rfc/rfc9393#section-4.1)
