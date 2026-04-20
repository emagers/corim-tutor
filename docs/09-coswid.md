# CoSWID — software-identity tags (companion to lesson 09)

CoSWID (Concise Software Identification, RFC 9393) describes a piece of
**software** (firmware, libraries, OS images) in CBOR form. Inside CoRIM,
CoSWIDs live alongside CoMIDs in the `tags` array.

**CoSWID vs CoMID:** Use a **CoMID** to describe a hardware module or device
class (e.g., "this is a Cortex-M4 MCU with these measurement triples"). Use a
**CoSWID** to describe a firmware image or software component (e.g., "this is
OpenSSL 1.1.1k with SHA-256 hash ABC…").

---

## 1. CoSWID top-level fields

A valid CoSWID JSON has these key fields. **All JSON keys use hyphens**
(e.g. `tag-id`, `software-name`), not underscores.

| Field | Type | Required? | Notes |
|-------|------|-----------|-------|
| `tag-id` | string (URI or UUID) | Yes | Globally unique identifier for this tag |
| `tag-version` | integer | Yes | Starts at 0, increments on revisions |
| `software-name` | string | Yes | Human-readable product name (e.g., "MyApp") |
| `software-version` | string | No | Version string (e.g., "1.2.3") |
| `version-scheme` | string | No | How to interpret `software-version`: `multipartnumeric`, `semver`, `alphanumeric`, `decimal`, or `multipartnumeric+suffix` |
| `entity` | array | No | ≥1 entity; each has `entity-name`, `regid` (optional), and `role` |
| `payload` | object | No | Hash-verifiable file metadata (digests, sizes) |
| `evidence` | object | No | Proof or provenance (e.g., audit log) |
| `link` | array | No | Links to related resources (documentation, upgrades, etc.) |

---

## 2. Entity roles — spec vs veraison JSON

RFC 9393 registers role names as single tokens that serialize to small
integers on the wire. The veraison JSON binding accepts camelCase
spellings and transforms them to the RFC 9393 registered names on CBOR
encoding.

| Role (veraison JSON) | RFC 9393 name | CBOR int |
|----------------------|---------------|---------:|
| `tagCreator`         | `tag-creator` | 1        |
| `softwareCreator`    | `software-creator` | 2   |
| `aggregator`         | `aggregator`  | 3        |
| `distributor`        | `distributor` | 4        |
| `licensor`           | `licensor`    | 5        |
| `maintainer`         | `maintainer`  | 6        |

> **Spec vs veraison JSON:** Write the camelCase form (`tagCreator`,
> `softwareCreator`) in your JSON. The library maps the JSON names to
> the RFC 9393 kebab-case tokens, and ultimately to the CBOR integer
> labels, on encoding.

| Role | Meaning |
|------|---------|
| `tagCreator` | Authored and signed this CoSWID tag |
| `softwareCreator` | Created/owns the software being described |
| `aggregator` | Aggregated this with other CoSWIDs |
| `distributor` | Distributed the software |
| `licensor` | Holds the license |
| `maintainer` | Maintains the software |

**Case matters:** `tagCreator` (not `TagCreator` or `tagcreator`).

---

## 3. Version scheme values

If you include `version-scheme`, choose one of these strings:

- `multipartnumeric` — dot-separated numeric: `1.2.3.4`
- `semver` — semantic versioning: `1.2.3-rc1+build.123`
- `alphanumeric` — mixed alphanumerics: `v1.2b3alpha`
- `decimal` — single decimal number: `1.5`
- `multipartnumeric+suffix` — numeric parts plus text: `1.2.3-hotfix`

---

## 4. Fields lesson 09 requires

The checker verifies the following in your JSON file:

| Field | Requirement |
|-------|-------------|
| `tag-id` | non-empty string |
| `software-name` | **exactly** `"MyApp"` |
| `software-version` | **exactly** `"1.2.3"` |
| `entity[].role` | at least one entity lists `"tagCreator"` |

Pick any `tag-id` you like (e.g. `example.com/myapp/1`), add a `tag-version`,
set `version-scheme` to one of the values in §3 (`multipartnumeric` is a safe
pick), and include at least one entity with `role` containing `"tagCreator"`.

The scaffold in `work/09-coswid/coswid.json` already has these fields wired up;
you only need to fill in the values.

---

## 5. CoSWID with payload (file digests)

Many real CoSWIDs include a `payload` object that lists files and their cryptographic hashes:

```json
{
  "tag-id": "example.com/firmware/bl/2",
  "tag-version": 0,
  "software-name": "Bootloader",
  "software-version": "2.1.0",
  "version-scheme": "multipartnumeric",
  "entity": [
    {
      "entity-name": "ACME Ltd.",
      "role": ["softwareCreator"]
    }
  ],
  "payload": {
    "files": [
      {
        "name": "bl-v2.1.0.elf",
        "hash": {
          "alg": "sha-256",
          "value": "5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="
        }
      }
    ]
  }
}
```

The `payload` is optional but useful when you want the CoSWID to certify specific
file digests — for example, to ensure a firmware image hasn't been tampered with
during distribution.

---

## 6. CBOR tags and serialization

In CBOR form, a CoSWID is tagged with **tag 505** (legacy RFC 9393 tag
1398229316 also exists but is now de-emphasized). Inside a CoRIM, the CoSWID
is:

1. Serialized to CBOR bytes
2. Wrapped with tag 505
3. Base64-encoded as part of the CoRIM's `tags` array

When you `cocli corim display --file my-signed-corim.cbor`, you'll see:

```
505( {                    ← CoSWID tag
  0: "example.com/…",    ← tag-id
  1: 0,                  ← tag-version
  3: "MyApp",            ← software-name
  4: "1.2.3",            ← software-version
  …
})
```

---

## 7. Further reading

- [RFC 9393 — Concise Software Identification (CoSWID) Tags](https://www.rfc-editor.org/rfc/rfc9393)
- [draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
