package main

import (
	"fmt"

	"github.com/veraison/corim/comid"
)

// loadComid reads and parses comid.json from the learner's directory.
func loadComid(path string) (*comid.Comid, *Finding) {
	b, p, err := readFile(path, "comid.json")
	if err != nil {
		f := Finding{Ok: false, Msg: fmt.Sprintf("could not read %s: %v", p, err)}
		return nil, &f
	}
	c := comid.NewComid()
	if err := c.FromJSON(b); err != nil {
		f := Finding{Ok: false, Msg: fmt.Sprintf("%s: not valid CoMID JSON: %v", p, err)}
		return nil, &f
	}
	return c, nil
}

// ---------- Lesson 03: CoMID skeleton ----------

func lessonComidSkeleton() Lesson {
	return Lesson{
		ID:    "03-comid-skeleton",
		Title: "CoMID — the minimum viable document",
		Companion: "docs/03-comid-skeleton.md",
		Concept: `A Concise Module Identifier (CoMID) is the workhorse payload of CoRIM.
Minimum required fields (per draft-ietf-rats-corim §5):

   tag-identity   (key 1)  — uniquely identifies this tag. 'id' is either
                             a UUID or a URI-like text, plus an integer
                             'tag-version' (starts at 0, increments on revisions).
   triples        (key 4)  — at least one triple map must be present.

Optional but recommended:
   lang           (key 0)
   entities       (key 2)  — who created/maintains the tag, each with a 'role'.
   linked-tags    (key 3)  — references to other CoMID tags (supplements/replaces/patches).

────────────────────────────────────────────────────────────
Role names — spec vs veraison JSON
────────────────────────────────────────────────────────────
The CoRIM CDDL defines role names in kebab-case (they map to integer
labels on the wire). Veraison's JSON binding uses camelCase and its
interpreter will transform the camelCase JSON back to the spec's
kebab-case on serialization to CBOR.

   spec (CDDL / CBOR)     veraison JSON     CBOR int
   ──────────────────     ─────────────     ────────
   tag-creator            tagCreator        0
   creator                creator           1
   maintainer             maintainer        2

So in the JSON you write for the scaffolds, use "tagCreator" — the
library turns it into the spec-compliant "tag-creator" (CBOR int 0)
for you.

Serialization: CoMIDs are independently tagged (CBOR tag 506) so they can
live inside a CoRIM 'tags' array as byte strings.
`,
		Exercise: `Open comid.json in your scaffold directory. Replace the TODO
placeholders so that:

  • tag-identity.id is a sensible string (e.g. "example.com/my-device/1")
  • tag-identity.tag-version starts at 0
  • you have at least ONE entity with role "tagCreator"
  • there is at least one reference-value triple (a stub is provided;
    don't touch it — later lessons will flesh it out)

Then:  corim-tutor check 03-comid-skeleton <dir>`,
		Scaffold: map[string]string{
			"comid.json": `{
  "lang": "en",
  "tag-identity": {
    "id": "TODO-choose-a-stable-identifier",
    "version": 0
  },
  "entities": [
    {
      "name": "TODO Your Org, Inc.",
      "regid": "https://example.com",
      "roles": ["TODO-replace-with-tagCreator"]
    }
  ],
  "triples": {
    "reference-values": [
      {
        "environment": {
          "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" } }
        },
        "measurements": [
          { "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] } }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			addF(&r, c.TagIdentity.TagID.String() != "" &&
				c.TagIdentity.TagID.String() != "TODO-choose-a-stable-identifier",
				"tag-identity.id is set to a real value")
			addF(&r, c.Entities != nil && len(c.Entities.Values) > 0, "has at least one entity")
			hasTagCreator := false
			if c.Entities != nil {
				for _, e := range c.Entities.Values {
					for _, role := range e.Roles {
						if role.String() == "tagCreator" {
							hasTagCreator = true
						}
					}
				}
			}
			addF(&r, hasTagCreator, `at least one entity has role "tagCreator"`)
			addF(&r, c.Triples.ReferenceValues != nil && len(c.Triples.ReferenceValues.Values) >= 1,
				"at least one reference-value triple is present")
			if err := c.Valid(); err != nil {
				addF(&r, false, "CoMID failed library Valid(): "+err.Error())
			} else {
				addF(&r, true, "CoMID passes veraison/corim Valid()")
			}
			r.Pass = allPass(&r)
			if !r.Pass {
				r.Hints = []string{
					`Roles are case-sensitive in CoMID JSON: use exactly "tagCreator".`,
					`"regid" must be a URI if present — "https://example.com" is fine.`,
				}
			}
			return r
		},
	}
}

// ---------- Lesson 04: class + instance ----------

func lessonClassInstance() Lesson {
	return Lesson{
		ID:    "04-class-instance",
		Title: "Environment — class, instance, and group",
		Companion: "docs/04-class-instance.md",
		Concept: `Every triple in CoMID targets an *environment*. An environment is
scoped by up to three identifiers (draft §5.1.4):

   class     — a 'type' of thing   e.g. "Arm CCA Platform v1" (OID/UUID/ImplID)
   instance  — a specific unit     e.g. a UEID or UUID of one device
   group     — a set/family        e.g. UUID that groups a batch

You use *class* for reference values that apply to every device of a model
("firmware digest for RoadRunner v2"). You use *instance* to endorse a
specific device ("this UEID's public attestation key is X"). Group is used
for reference values shared by a set (e.g. a keyshare group).

class.id supports two spec-defined ID types (draft §5.1.4.1.4):
   { "type":"oid",    "value":"2.5.2.8192" }
   { "type":"uuid",   "value":"31fb5abf-023e-4992-aa4e-95f9c1503bfa" }

Profile-specific extensions add more types. For example, the PSA
profile defines:
   { "type":"psa.impl-id",   "value":"<base64-encoded 32 bytes>" }
   { "type":"psa.refval-id", "value":{...} }
These are ONLY valid when the enclosing CoRIM declares the PSA
profile — they are not part of the base draft.

instance.type spec base types are "ueid" (RFC 9711) and "uuid". The
veraison library also accepts "bytes" as an escape hatch for opaque
instance identifiers, but that is a veraison extension, not a base
spec type — prefer "ueid" or "uuid" for interoperable content.
`,
		Exercise: `Edit comid.json so the single reference-value uses an environment
with BOTH:
  • class with id.type = "uuid"    AND vendor = "ACME Ltd."
  • instance with type = "ueid"

(The scaffold starts with oid/no-instance — adjust it.)`,
		Scaffold: map[string]string{
			"comid.json": `{
  "tag-identity": { "id": "example.com/roadrunner/1", "version": 0 },
  "entities": [{"name":"ACME Ltd.","regid":"https://acme.example","roles":["tagCreator"]}],
  "triples": {
    "reference-values": [
      {
        "environment": {
          "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" } }
        },
        "measurements": [
          { "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] } }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			if c.Triples.ReferenceValues == nil || len(c.Triples.ReferenceValues.Values) == 0 {
				addF(&r, false, "no reference-values found")
				return r
			}
			rv := c.Triples.ReferenceValues.Values[0]
			cls := rv.Environment.Class
			addF(&r, cls != nil, "environment has a class")
			if cls != nil {
				addF(&r, cls.ClassID != nil && cls.ClassID.Type() == "uuid",
					`class.id.type == "uuid"`)
				addF(&r, cls.GetVendor() == "ACME Ltd.", `class.vendor == "ACME Ltd."`)
			}
			inst := rv.Environment.Instance
			addF(&r, inst != nil, "environment has an instance")
			if inst != nil {
				addF(&r, inst.Type() == "ueid", `instance.type == "ueid"`)
			}
			if err := c.Valid(); err != nil {
				addF(&r, false, "Valid() failed: "+err.Error())
			}
			r.Pass = allPass(&r)
			if !r.Pass {
				r.Hints = []string{
					`A UUID v4 looks like "31fb5abf-023e-4992-aa4e-95f9c1503bfa".`,
					`A UEID is base64. Example: "At6tvu/erQ==".`,
				}
			}
			return r
		},
	}
}

// ---------- Lesson 05: reference-triples ----------

func lessonReferenceTriple() Lesson {
	return Lesson{
		ID:    "05-reference-triple",
		Title: "Reference triples — the golden values",
		Companion: "docs/05-reference-triple.md",
		Concept: `A reference-triples-map entry = (environment, [measurement, …]).
Each MEASUREMENT is a (mkey, mval) pair where mval carries the actual
expected state: digests, SVN, versions, flags, raw bytes, etc.

The 90% case: ship a SHA-256 digest of a firmware image.

Important mval fields (see §5.1.4.1 of the draft):
   digests           — array of "alg;base64-encoded-bytes"
   svn               — security-version. Either an exact-value or min-value.
   version           — {scheme, value} human-readable version
   raw-value / raw-value-mask
   flags             — is-secure / is-debug / is-configured / is-recovery / ...
   mac-addr, ip-addr, serial-number, ueid, uuid

A Verifier matches EVIDENCE measurements against ANY reference-value whose
environment matches. A match on digest = "accept". A mismatch = "reject".
`,
		Exercise: `Produce a CoMID with EXACTLY ONE reference-value that:
  • targets an environment with class.id.type="oid"
  • contains at least TWO measurements
  • both measurements have a sha-256 digest
  • at least one measurement specifies an svn with exact-value >= 1`,
		Scaffold: map[string]string{
			"comid.json": `{
  "tag-identity": { "id": "example.com/fw/1", "version": 0 },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "reference-values": [
      {
        "environment": {
          "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" },
                     "vendor": "ACME Ltd.", "model": "RoadRunner" }
        },
        "measurements": [
          {
            "key": { "type": "uint", "value": 0 },
            "value": {
              "digests": ["sha-256;REPLACE_WITH_BASE64_OF_32_BYTES"],
              "svn":     { "type": "exact-value", "value": 1 }
            }
          },
          {
            "key": { "type": "uint", "value": 1 },
            "value": {
              "digests": ["sha-256;REPLACE_WITH_ANOTHER_32_BYTE_DIGEST"]
            }
          }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			if c.Triples.ReferenceValues == nil || len(c.Triples.ReferenceValues.Values) != 1 {
				addF(&r, false, "exactly one reference-value is required")
				r.Pass = false
				return r
			}
			rv := c.Triples.ReferenceValues.Values[0]
			addF(&r, rv.Environment.Class != nil && rv.Environment.Class.ClassID != nil &&
				rv.Environment.Class.ClassID.Type() == "oid",
				`environment.class.id.type == "oid"`)
			addF(&r, len(rv.Measurements.Values) >= 2, "at least two measurements")
			digCount := 0
			svnOK := false
			for _, m := range rv.Measurements.Values {
				if m.Val.Digests != nil && len(*m.Val.Digests) >= 1 {
					digCount++
				}
				if m.Val.SVN != nil {
					svnOK = true
				}
				_ = m
			}
			addF(&r, digCount >= 2, "each of the two measurements has at least one digest")
			addF(&r, svnOK, "at least one measurement has an svn")
			if err := c.Valid(); err != nil {
				addF(&r, false, "Valid() failed: "+err.Error())
			}
			r.Pass = allPass(&r)
			if !r.Pass {
				r.Hints = []string{
					`Digest format is "alg;base64". sha-256 needs 32 raw bytes; base64 of them is 44 chars ending "=".`,
					`Quick sample digest: "sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw=".`,
				}
			}
			return r
		},
	}
}

// ---------- Lesson 06: endorsed-triples ----------

func lessonEndorsementTriple() Lesson {
	return Lesson{
		ID:    "06-endorsement-triple",
		Title: "Endorsed triples — augmenting Evidence",
		Companion: "docs/06-endorsement-triple.md",
		Concept: `An ENDORSED triple says "on top of what the Attester proves, the
supplier additionally claims that ... holds for this environment."

Classic use: bind a *minimum acceptable* firmware SVN to a class of devices.
Evidence says "SVN=7"; the endorsement says "min-svn=3"; 7 ≥ 3 ⇒ accept.

Shape is structurally identical to a reference-triple (environment +
measurements), but the semantics differ:

  reference-triple: "these values are the truth, compare exactly".
  endorsed-triple:  "these values are a supplier claim that amends the
                    evidence", typically using min-svn / flags.
`,
		Exercise: `Produce a CoMID that contains ONE endorsed-value in which:
  • environment targets class.id.type="uuid"
  • one measurement uses svn of type "min-value" (NOT "exact-value") with
    value = 2
  • that same measurement sets flags is-secure = true`,
		Scaffold: map[string]string{
			"comid.json": `{
  "tag-identity": { "id": "example.com/endorsement/1", "version": 0 },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "endorsed-values": [
      {
        "environment": {
          "class": { "id": { "type": "uuid", "value": "31fb5abf-023e-4992-aa4e-95f9c1503bfa" } }
        },
        "measurements": [
          {
            "key": { "type": "uint", "value": 0 },
            "value": {
              "svn":   { "type": "TODO-set-to-min-value", "value": 0 },
              "flags": { "is-secure": false }
            }
          }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			if c.Triples.EndorsedValues == nil || len(c.Triples.EndorsedValues.Values) == 0 {
				addF(&r, false, "no endorsed-values found")
				return r
			}
			ev := c.Triples.EndorsedValues.Values[0]
			addF(&r, ev.Environment.Class != nil && ev.Environment.Class.ClassID != nil &&
				ev.Environment.Class.ClassID.Type() == "uuid",
				`environment.class.id.type == "uuid"`)
			minOK := false
			secOK := false
			for _, m := range ev.Measurements.Values {
				if m.Val.SVN != nil {
					// best we can do without introspection: check JSON shape via Valid + roundtrip
					b, _ := m.Val.SVN.MarshalJSON()
					s := string(b)
					if containsAll(s, `"min-value"`, `2`) {
						minOK = true
					}
				}
				if m.Val.Flags != nil && m.Val.Flags.IsSecure != nil && *m.Val.Flags.IsSecure {
					secOK = true
				}
			}
			addF(&r, minOK, `a measurement has svn {type:"min-value", value:2}`)
			addF(&r, secOK, `a measurement has flags.is-secure == true`)
			if err := c.Valid(); err != nil {
				addF(&r, false, "Valid() failed: "+err.Error())
			}
			r.Pass = allPass(&r)
			return r
		},
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !stringsContains(s, sub) {
			return false
		}
	}
	return true
}

// avoids an import cycle w/ strings by using a local helper
func stringsContains(s, sub string) bool {
	// delegate to strings.Contains
	return indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	n, m := len(s), len(sub)
	if m == 0 {
		return 0
	}
	for i := 0; i+m <= n; i++ {
		if s[i:i+m] == sub {
			return i
		}
	}
	return -1
}

// ---------- Lesson 07: attest-key-triples ----------

func lessonAttestKeyTriple() Lesson {
	return Lesson{
		ID:    "07-attest-key-triple",
		Title: "Attester verification keys — binding a key to an environment",
		Companion: "docs/07-attest-key-triple.md",
		Concept: `Evidence is only trustworthy if you know which PUBLIC KEY to verify
its signature with. That binding is provided by attest-key-triples
(attester-verification-keys in JSON), key 3 of the triples-map.

Each entry says: "for environment E, accept Evidence signed by any of
these keys". Keys are expressed via CoSWID crypto-key choices:
   "pkix-base64-key"        — PEM-encoded SubjectPublicKeyInfo
   "pkix-base64-cert"       — PEM-encoded X.509 cert
   "thumbprint"             — sha-... of the DER SPKI
   "cose-key"               — full COSE_Key structure

Note: this exercise builds a single-key entry to keep things simple,
but the CDDL allows an array of keys per environment (for key rollover
or multi-algorithm support).
`,
		Exercise: `Create a CoMID with ONE attester-verification-keys entry:
  • environment.instance.type = "uuid"
  • exactly ONE verification-key of type "pkix-base64-key" (use the
    placeholder PEM in the scaffold as-is — it's a valid P-256 public key)
`,
		Scaffold: map[string]string{
			"comid.json": `{
  "tag-identity": { "id": "example.com/keys/1", "version": 0 },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "attester-verification-keys": [
      {
        "environment": {
          "instance": { "type": "TODO-uuid-or-ueid",
                        "value": "31fb5abf-023e-4992-aa4e-95f9c1503bfa" }
        },
        "verification-keys": [
          {
            "type":  "pkix-base64-key",
            "value": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEW1BvqF+/ry8BWa7ZEMU1xYYHEQ8B\nlLT4MFHOaO+ICTtIvrEeEpr/sfTAP66H2hCHdb5HEXKtRKod6QLcOLPA1Q==\n-----END PUBLIC KEY-----"
          }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			if c.Triples.AttestVerifKeys == nil || len(*c.Triples.AttestVerifKeys) == 0 {
				addF(&r, false, "no attester-verification-keys found")
				return r
			}
			av := (*c.Triples.AttestVerifKeys)[0]
			addF(&r, av.Environment.Instance != nil && av.Environment.Instance.Type() == "uuid",
				`environment.instance.type == "uuid"`)
			addF(&r, len(av.VerifKeys) == 1, "exactly one verification key")
			if len(av.VerifKeys) > 0 {
				addF(&r, av.VerifKeys[0].Type() == "pkix-base64-key",
					`verification-key.type == "pkix-base64-key"`)
			}
			if err := c.Valid(); err != nil {
				addF(&r, false, "Valid() failed: "+err.Error())
			}
			r.Pass = allPass(&r)
			return r
		},
	}
}

// ---------- Lesson 08: dev-identity-triples ----------

func lessonDevIdentityTriple() Lesson {
	return Lesson{
		ID:    "08-dev-identity-triple",
		Title: "Device identity keys — attesting to who the device is",
		Companion: "docs/08-dev-identity-triple.md",
		Concept: `Device identity keys differ from attestation keys: they identify the
DEVICE (think: OEM-provisioned IDevID in IEEE 802.1AR terms), whereas an
attestation key signs evidence.

In the spec CDDL this triple is called "identity-triples" and sits at
key 2 of the triples-map. Veraison's JSON binding calls it
"dev-identity-keys" (camelCase-ish); the interpreter maps the JSON name
back to the spec's identity-triples when encoding to CBOR.

Each entry binds a crypto key to an instance-scoped environment —
typically a UEID.

Why split identity from attestation? Key rotation and lifecycle differ.
A device may rotate attestation keys per boot while its identity key
lives with the hardware.
`,
		Exercise: `Create a CoMID with ONE dev-identity-keys entry:
  • environment.instance.type = "ueid"
  • one verification key of type "pkix-base64-cert" (use the provided PEM)
`,
		Scaffold: map[string]string{
			"comid.json": `{
  "tag-identity": { "id": "example.com/idevid/1", "version": 0 },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "dev-identity-keys": [
      {
        "environment": {
          "instance": { "type": "TODO", "value": "At6tvu/erQ==" }
        },
        "verification-keys": [
          {
            "type":  "TODO-pkix-base64-cert",
            "value": "-----BEGIN CERTIFICATE-----\nMIIBLDCB06ADAgECAgEBMAoGCCqGSM49BAMCMBYxFDASBgNVBAMTC0FDTUUgSURl\ndklEMB4XDTI2MDQxNzEzMTI0NloXDTM2MDQxNzEzMTI0NlowFjEUMBIGA1UEAxML\nQUNNRSBJRGV2SUQwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAATTfhzvXkGsxg60\nq2wA1Zh9+Tlh1wLM/qVxKsiyDK8mMa7pZb0tZ7IXFZyxikozff7eFiReq/nWEFlF\nRzmRqQCXoxIwEDAOBgNVHQ8BAf8EBAMCB4AwCgYIKoZIzj0EAwIDSAAwRQIhAMXg\nkJDe3EfXwtUrsZHM7wHKcWbRhIR7WIEiNuMxveH0AiAftxo9BSEdMfSTbyaicaam\nuG7WkAn0FHzOixCu7cnGMw==\n-----END CERTIFICATE-----"
          }
        ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			if c.Triples.DevIdentityKeys == nil || len(*c.Triples.DevIdentityKeys) == 0 {
				addF(&r, false, "no dev-identity-keys found")
				return r
			}
			di := (*c.Triples.DevIdentityKeys)[0]
			addF(&r, di.Environment.Instance != nil && di.Environment.Instance.Type() == "ueid",
				`environment.instance.type == "ueid"`)
			addF(&r, len(di.VerifKeys) >= 1, "at least one verification key")
			if len(di.VerifKeys) > 0 {
				addF(&r, di.VerifKeys[0].Type() == "pkix-base64-cert",
					`verification-key.type == "pkix-base64-cert"`)
			}
			if err := c.Valid(); err != nil {
				addF(&r, false, "Valid() failed: "+err.Error())
			}
			r.Pass = allPass(&r)
			return r
		},
	}
}
