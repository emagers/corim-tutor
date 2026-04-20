# Attester verification keys — binding a key to an environment (companion to lesson `07-attest-key-triple`)

An attester-verification-keys triple binds one or more public cryptographic keys
to an environment. It says: "for environment E, accept Evidence signed by any of
these keys". This is how a Verifier knows which public key to use to verify an
Evidence signature.

> **Spec note:** in the CoRIM CDDL this triple-type is called
> `attest-key-triples` and occupies **key 3** of the triples-map. The
> veraison JSON binding calls the array `attester-verification-keys`.

---

## 1. Structure of an attest-key-triple

```json
{
  "environment": {
    "instance": {
      "type": "uuid",
      "value": "31fb5abf-023e-4992-aa4e-95f9c1503bfa"
    }
  },
  "verification-keys": [
    {
      "type": "pkix-base64-key",
      "value": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEW1BvqF+/ry8BWa7ZEMU1xYYHEQ8B…\n-----END PUBLIC KEY-----"
    }
  ]
}
```

Each triple contains:
- **environment:** The scope (typically an instance, sometimes a class).
- **verification-keys:** An array of one or more crypto keys.

---

## 2. Verification-key types

Each key has a `type` that describes how the value is encoded. Here are all four:

### pkix-base64-key — PEM-encoded SubjectPublicKeyInfo

```json
{
  "type": "pkix-base64-key",
  "value": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEW1BvqF+/ry8BWa7ZEMU1xYYHEQ8B\nlLT4MFHOaO+ICTtIvrEeEpr/sfTAP66H2hCHdb5HEXKtRKod6QLcOLPA1Q==\n-----END PUBLIC KEY-----"
}
```

**Format:** PEM-encoded (RFC 5280) SubjectPublicKeyInfo (SPKI). The value is a
complete PEM text block with BEGIN/END markers. Works with ECDSA, RSA, EdDSA.

**Gotcha:** The value is the literal PEM string, including newlines (`\n`).
Veraison's JSON parser normalizes them.

### pkix-base64-cert — PEM-encoded X.509 certificate

```json
{
  "type": "pkix-base64-cert",
  "value": "-----BEGIN CERTIFICATE-----\nMIIBLDCB06ADAgECAgEBMAoGCCqGSM49BAMCMBYxFDASBgNVBAMTC0FDTUUgSURl…\n-----END CERTIFICATE-----"
}
```

**Format:** PEM-encoded X.509 certificate. The Verifier extracts the public key
from the SubjectPublicKeyInfo inside.

**Use:** When you have a cert (e.g., IDevID or leaf attestation cert) and want
to bind it directly.

### thumbprint — Hash of DER-encoded SPKI

```json
{
  "type": "thumbprint",
  "value": "sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="
}
```

**Format:** Same digest format as measurements: `"alg;base64"`. The base64 is
of the SHA-256 (or other hash) of the DER-encoded SubjectPublicKeyInfo.

**Use:** When you want a compact fingerprint (good for bandwidth-constrained
scenarios). Verifier must have the actual key from another source (e.g., a
separate certificate chain).

### cose-key — Full COSE_Key structure

```json
{
  "type": "cose-key",
  "value": {
    "1": -7,
    "3": -7,
    "-1": 1,
    "-2": "ALBk9H-t3o...",
    "-3": "AYX8Vu..."
  }
}
```

**Format:** A CBOR-serialized COSE_Key (RFC 9052 §7) encoded as JSON.

**Use:** Advanced scenarios where you need to specify algorithm constraints or
encode keys in COSE format directly.

---

## 3. Type selection guide

| Type | When to use |
|------|-------------|
| `pkix-base64-key` | You have the public key in PEM format; most common |
| `pkix-base64-cert` | You have an X.509 cert (IDevID, leaf attestation cert) |
| `thumbprint` | Bandwidth-limited; key must be delivered separately |
| `cose-key` | COSE native; algorithms need explicit specification |

For most lesson exercises, **use `pkix-base64-key`**.

---

## 4. Key-bound vs cert-bound triples

**Key-bound** (pkix-base64-key):
```json
"verification-keys": [
  {
    "type": "pkix-base64-key",
    "value": "-----BEGIN PUBLIC KEY-----\n…\n-----END PUBLIC KEY-----"
  }
]
```

- Verifier trusts the key directly (no cert chain).
- Simpler but requires secure key distribution.
- Common in IoT scenarios with pre-shared keys.

**Cert-bound** (pkix-base64-cert):
```json
"verification-keys": [
  {
    "type": "pkix-base64-cert",
    "value": "-----BEGIN CERTIFICATE-----\n…\n-----END CERTIFICATE-----"
  }
]
```

- The cert carries the public key + identity assertions (CN, etc.).
- Verifier can chain-validate up to a root CA.
- Common in PKI scenarios.

Both are valid; choice depends on your trust model.

---

## 5. Multiple keys (key rotation)

A single attest-key-triple can list multiple keys:

```json
{
  "environment": {
    "class": {
      "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" }
    }
  },
  "verification-keys": [
    {
      "type": "pkix-base64-key",
      "value": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE…key1…\n-----END PUBLIC KEY-----"
    },
    {
      "type": "pkix-base64-key",
      "value": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE…key2…\n-----END PUBLIC KEY-----"
    }
  ]
}
```

**Meaning:** "Evidence for this environment signed by *either* key1 or key2 is
acceptable." This supports key rotation without issuing a new CoMID.

---

## 6. Building lesson 07's CoMID

The exercise asks for:

- a single entry in `triples.attester-verification-keys`
- whose `environment.instance.type == "uuid"` (pick any well-formed UUIDv4)
- carrying one `verification-keys[0]` of type `pkix-base64-key` holding a **real**
  PEM-encoded public key (P-256 is fine — the check parses the PEM, it does
  not compute a signature).

You already know the CoMID envelope from lessons 03 and 04, so all you need is
to add the `attester-verification-keys` array to `triples`, shaped like the
snippets in §4 and §5 above. Avoid copy/pasting a dummy key — generate one
yourself with:

```
openssl ecparam -name prime256v1 -genkey -noout |
  openssl ec -pubout
```

and paste that PEM (newlines as `\n`) into the JSON.

---

## 7. Further reading

- [draft-ietf-rats-corim §5.2 — Attester Verification Keys](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [RFC 5280 — Internet X.509 Public Key Infrastructure Certificate and CRL Profile](https://www.rfc-editor.org/rfc/rfc5280)
- [RFC 9052 — CBOR Object Signing and Encryption (COSE): Structures and Process](https://www.rfc-editor.org/rfc/rfc9052)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
