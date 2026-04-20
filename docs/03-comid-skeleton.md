# CoMID skeleton — the minimum viable document (companion to lesson `03-comid-skeleton`)

A Concise Module Identifier (CoMID) is a CBOR-encoded JSON structure that
bundles identification, provenance, and measurement data. This page shows the
smallest valid CoMID from top to bottom.

---

## 1. A minimal valid CoMID

Here is the complete smallest CoMID you can create:

```json
{
  "tag-identity": {
    "id": "example.com/my-device/1",
    "version": 0
  },
  "entities": [
    {
      "name": "ACME Ltd.",
      "regid": "https://acme.example",
      "roles": ["tagCreator"]
    }
  ],
  "triples": {
    "reference-values": [
      {
        "environment": {
          "class": {
            "id": {
              "type": "oid",
              "value": "1.3.6.1.4.1.99999"
            }
          }
        },
        "measurements": [
          {
            "value": {
              "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="]
            }
          }
        ]
      }
    ]
  }
}
```

It has:
- **tag-identity**: unique ID + version 0 (start of versioning)
- **entities**: author/creator of the tag
- **triples**: at least one triple (a class definition + measurements)

---

## 2. Top-level required and optional fields

CoMID maps (per draft-ietf-rats-corim §5) use CBOR integer keys. In JSON you
see string keys; the CBOR translation happens during encoding. The CBOR tag
for a CoMID is **506**.

| JSON key | CBOR key | Required? | Type | Notes |
|----------|----------|-----------|------|-------|
| `tag-identity` | 1 | **Yes** | object | Uniquely identifies this tag and its version |
| `entities` | 2 | No | array | Who created, maintains this tag — each has a role |
| `linked-tags` | 3 | No | array | References to other CoMIDs (supplements / replaces / patches) |
| `triples` | 4 | **Yes** | object | Key-value map of triple types (see below) |
| `lang` | 0 | No | string | BCP 47 language tag (e.g., "en", "en-US") |

---

## 3. tag-identity structure

Every CoMID must have a `tag-identity` that uniquely identifies it globally
and tracks versions as the CoMID evolves.

```json
"tag-identity": {
  "id": "example.com/my-device/1",
  "version": 0
}
```

| Field | Type | Notes |
|-------|------|-------|
| `id` | string | **UUID** (RFC 4122, e.g. `"31fb5abf-023e-4992-aa4e-95f9c1503bfa"`) OR a **URI-like text** (e.g. `"https://example.com/device/model-x"` or `"example.com/fw/rr2/v1"`) |
| `version` | integer | Starts at **0**. Increment every time you change the CoMID and re-issue it. (In the CoRIM CDDL this field is spelt `tag-version`; the veraison JSON binding accepts both `"version"` and `"tag-version"`.) |

**Gotcha:** The `id` field itself is not a structured identifier — it is a
single opaque string, either a UUID or a freeform text ID. It does not have a
separate `type` field. Use a UUID if you want a globally unique identifier; use
a URI if you want human-readable versioning/naming.

---

## 4. Entities and roles

Every CoMID should declare who created and maintains it via the `entities` array.
Each entity has a `name`, optional `regid` (registration ID / URI), and a `roles`
array.

```json
"entities": [
  {
    "name": "ACME Ltd.",
    "regid": "https://acme.example",
    "roles": ["tagCreator"]
  },
  {
    "name": "Device OEM Inc.",
    "regid": "https://oem.example",
    "roles": ["creator", "maintainer"]
  }
]
```

| Role (veraison JSON) | Spec name (CDDL) | CBOR int | Meaning |
|----------------------|------------------|---------:|---------|
| `tagCreator`         | `tag-creator`    | 0        | The entity that created this specific CoMID tag (payload). |
| `creator`            | `creator`        | 1        | The original creator of the device or software being described. |
| `maintainer`         | `maintainer`     | 2        | The entity responsible for keeping this information up-to-date. |

> **Spec vs veraison JSON:** The CoRIM CDDL defines role names in
> kebab-case (`tag-creator`, etc.). The veraison library's JSON binding
> uses camelCase (`tagCreator`, etc.) because of Go/JSON convention.
> The library's encoder transforms the camelCase JSON into the
> spec-compliant kebab-case (and ultimately the CBOR integer label)
> on serialization. **Write the camelCase form in your JSON.**

**Gotcha:** Role strings are **case-sensitive**. Use exactly `"tagCreator"`,
`"creator"`, `"maintainer"` (not `"TagCreator"` or `"tagcreator"`).

**Gotcha:** `regid` must be a valid URI if supplied (e.g., `"https://example.com"`
is good; a bare company name is not).

---

## 5. Triples structure

The `triples` object is a map of triple-types to arrays of triple objects.
For lesson 03, you only need `reference-values`.

```json
"triples": {
  "reference-values": [
    { /* ... reference-value triple ... */ }
  ],
  "endorsed-values": [
    { /* ... endorsed-value triple ... */ }
  ],
  "attester-verification-keys": [
    { /* ... attest key triple ... */ }
  ],
  "dev-identity-keys": [
    { /* ... dev identity triple ... */ }
  ]
}
```

Each triple contains an `environment` and a `measurements` array (or
`verification-keys` array for key triples).

---

## 6. CBOR serialization and the tag 506

When a CoMID is serialized to CBOR for transmission or storage:

1. The JSON above is encoded to CBOR.
2. The whole result is wrapped in **CBOR tag 506** (called `concise-mid-tag`).
3. This tagged CBOR byte string is what you see in a CoRIM `tags` array.

In the CBOR diagnostic notation:
```
506({
  1: "example.com/my-device/1",
  0: "en",
  2: [ ... entities ... ],
  4: { ... triples ... }
})
```

You don't need to write tag 506 yourself — the `veraison/corim` library does it
when you call `ToJSON()` or serialize. But you will see `506(…)` in `cocli corim display`
output.

---

## 7. Further reading

- [draft-ietf-rats-corim §5 — CoMID Structure](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 4122 — UUID](https://www.rfc-editor.org/rfc/rfc4122)
- [RFC 3986 — Uniform Resource Identifier (URI) Generic Syntax](https://www.rfc-editor.org/rfc/rfc3986)
- [RFC 8949 — Concise Binary Object Representation (CBOR)](https://www.rfc-editor.org/rfc/rfc8949)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
