# Device identity keys — attesting to who the device is (companion to lesson `08-dev-identity-triple`)

Device identity keys bind cryptographic credentials to an instance, establishing
that a specific device (identified by UEID or UUID) is authentic and provisioned
by the manufacturer. Unlike attestation keys which sign evidence at runtime,
device identity keys (per IEEE 802.1AR IDevID) are provisioned during
manufacture and identify the device hardware itself.

> **Spec note:** in the CoRIM CDDL this triple-type is called
> `identity-triples` and occupies **key 2** of the triples-map. The
> veraison JSON binding calls the array `dev-identity-keys`.
> (Key 3 is `attest-key-triples` — the lesson-07 kind; don't confuse
> the two.)

---

## 1. Structure of a dev-identity-triple

```json
{
  "environment": {
    "instance": {
      "type": "ueid",
      "value": "At6tvu/erQ=="
    }
  },
  "verification-keys": [
    {
      "type": "pkix-base64-cert",
      "value": "-----BEGIN CERTIFICATE-----\nMIIBLDCB06ADAgECAgEBMAoGCCqGSM49BAMCMBYxFDASBgNVBAMTC0FDTUUgSURl…\n-----END CERTIFICATE-----"
    }
  ]
}
```

Each dev-identity-key triple contains:
- **environment:** Usually instance-scoped (UEID or UUID of one device).
- **verification-keys:** One or more crypto credentials proving device identity.

---

## 2. Dev-identity vs attester-verification-keys

| Aspect | Attester-verification-keys | Dev-identity-keys |
|--------|----------------------------|-------------------|
| **Identifies what?** | Who signs evidence (attestation key holder) | Who the device is (device hardware) |
| **Environment scope** | Class or instance | Usually instance |
| **Instance type** | uuid / ueid | ueid / uuid |
| **Lifecycle** | May rotate per boot or release | Lives with hardware (IEEE 802.1AR) |
| **Example use** | "Evidence from device X is signed by key K" | "Device UEID=At6tvu… is OEM-provisioned device #123" |
| **Cert type** | Leaf attestation cert (signed by device) | IDevID or LDevID (signed by OEM) |

**Key difference:** Attestation keys prove *possession* of a key (I signed this
evidence). Identity keys prove *who you are* (I am device X, provisioned by ACME).

---

## 3. IEEE 802.1AR IDevID — OEM-provisioned identity

An IDevID (Initial Device Identifier) is an asymmetric key pair and associated
X.509 certificate provisioned at manufacture time, never updated. It establishes
the device's identity within the OEM's PKI.

**IDevID structure:**
```
CN=<device serial or unique ID>
O=ACME Ltd.
...
Signed by: OEM root CA
Validity: Lifetime (or long-lived)
```

Use IDevID certificates in CoMID via:

```json
{
  "type": "pkix-base64-cert",
  "value": "-----BEGIN CERTIFICATE-----\nMIIBLDCB06ADAgECAgEBMAoGCCqGSM49BAMCMBYxFDASBgNVBAMTC0FDTUUgSURl…\n-----END CERTIFICATE-----"
}
```

**Why IDevID?** It cannot be revoked or rotated by the device (OEM controls
it), so it's ideal for hardware identity and audit trails.

---

## 4. Verification-key types in dev-identity-triples

All four types are valid; here's typical usage:

| Type | Use in dev-identity |
|------|-------------------|
| `pkix-base64-key` | Public key extracted from an OEM-issued IDevID (less common) |
| `pkix-base64-cert` | **Most common**: the IDevID certificate itself |
| `thumbprint` | Fingerprint of the IDevID (compact, requires separate key distribution) |
| `cose-key` | COSE-native identity key (emerging in constrained IoT) |

For lesson 08 and most IoT scenarios, **use `pkix-base64-cert` with an IDevID**.

---

## 5. Instance-scoped environment

Device identity keys are almost always bound to a specific instance:

```json
"environment": {
  "instance": {
    "type": "ueid",
    "value": "At6tvu/erQ=="
  }
}
```

or

```json
"environment": {
  "instance": {
    "type": "uuid",
    "value": "31fb5abf-023e-4992-aa4e-95f9c1503bfa"
  }
}
```

**Why?** The identity key uniquely identifies *one* device. Binding it to a
class would be meaningless — you want to know the identity of a specific unit,
not a whole product line.

---

## 6. Building lesson 08's CoMID

The exercise wants a single entry under `triples.dev-identity-keys` with:

- `environment.instance.type == "ueid"` (UEID value must be valid base64 for
  a byte string of 7–33 bytes per
  [RFC 9711 §4.2.1](https://www.rfc-editor.org/rfc/rfc9711#section-4.2.1);
  the first byte is the UEID type tag)
- one `verification-keys[0]` of type `pkix-base64-cert` carrying a **real**
  X.509 certificate (the check parses the PEM with `crypto/x509`).

Generate a throwaway self-signed cert if you don't have one handy:

```
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 \
    -nodes -days 3650 -subj "/CN=ACME IDevID" -out idevid.pem -keyout idevid.key
```

Escape newlines as `\n` inside the JSON string. Reuse the CoMID envelope you
built in earlier lessons (tag-identity + one `tagCreator` entity) and add
`dev-identity-keys` under `triples`.

---

## 7. Key rotation and LDevID

While IDevID is fixed at manufacture, some deployments use **LDevID** (Local Device
Identifier) — a device-issued cert for operational use, typically signed by the
device's own private key. LDevID can be rotated and updated in the field.

For this course, focus on IDevID (simpler, manufacturer-provisioned). LDevID is
an advanced topic in IEEE 802.1AR.

---

## 8. Further reading

- [draft-ietf-rats-corim §5.3 — Device Identity Keys](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/)
- [IEEE 802.1AR — Secure Device Identity](https://standards.ieee.org/ieee/802.1AR/9685/)
- [RFC 5280 — Internet X.509 Public Key Infrastructure Certificate and CRL Profile](https://www.rfc-editor.org/rfc/rfc5280)
- [RFC 9334 — Remote ATtestation procedureS (RATS) Architecture](https://www.rfc-editor.org/rfc/rfc9334)
