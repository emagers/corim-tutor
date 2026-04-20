package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	b64std "encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/corim"
	"github.com/veraison/swid"
	cose "github.com/veraison/go-cose"
)

// ---------- Lesson 09: CoSWID ----------

func lessonCoswid() Lesson {
	return Lesson{
		ID:    "09-coswid",
		Title: "CoSWID — the software-identity half of CoRIM",
		Companion: "docs/09-coswid.md",
		Concept: `CoSWID (RFC 9393) is a CBOR-encoded Software Identification tag.
CoRIM can carry CoSWIDs alongside CoMIDs in its 'tags' array.

A minimum CoSWID needs:
   tag-id         — globally unique ID for this tag (UUID or URI text)
   tag-version    — starts at 0
   software-name  — human-readable product name
   entity         — ≥1 entity, at least one with role "softwareCreator"
                    or "tagCreator"

You typically add:
   version + version-scheme   — product version
   payload/evidence           — files and their digests

Use CoSWIDs when you want to describe a piece of software (a firmware
image, a library, a container). Use CoMIDs when you want to describe a
piece of hardware (or the module embedding a TCB).

────────────────────────────────────────────────────────────
CoSWID role names — spec vs veraison JSON
────────────────────────────────────────────────────────────
RFC 9393 defines role names as single tokens that serialize to small
integers. The veraison JSON binding accepts camelCase spellings and
transforms them to the RFC 9393 registered names on CBOR encoding.

   RFC 9393 (CBOR int)       veraison JSON
   ───────────────────       ─────────────
   tag-creator      (1)      tagCreator
   software-creator (2)      softwareCreator
   aggregator       (3)      aggregator
   distributor      (4)      distributor
   licensor         (5)      licensor
   maintainer       (6)      maintainer

CoSWIDs are tagged CBOR tag 505 (or 1398229316 for legacy RFC 9393).
`,
		Exercise: `Edit coswid.json so it:
  • has a tag-id, tag-version = 0, software-name "MyApp"
  • has a version "1.2.3"
  • includes exactly one entity with role "tagCreator"`,
		Scaffold: map[string]string{
			"coswid.json": `{
  "tag-id": "example.com/myapp/1",
  "tag-version": 0,
  "software-name": "TODO",
  "software-version": "TODO",
  "version-scheme": "multipartnumeric",
  "entity": [
    { "entity-name": "ACME Ltd.", "role": ["TODO-tagCreator"] }
  ]
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			b, p, err := readFile(path, "coswid.json")
			if err != nil {
				return CheckResult{Findings: []Finding{{Ok: false, Msg: fmt.Sprintf("%s: %v", p, err)}}}
			}
			s := swid.SoftwareIdentity{}
			if err := json.Unmarshal(b, &s); err != nil {
				return CheckResult{Findings: []Finding{{Ok: false, Msg: "invalid CoSWID JSON: " + err.Error()}}}
			}
			addF(&r, s.TagID.String() != "", "tag-id is set")
			addF(&r, s.SoftwareName == "MyApp", `software-name == "MyApp"`)
			addF(&r, s.SoftwareVersion == "1.2.3", `software-version == "1.2.3"`)
			hasTC := false
			for _, e := range s.Entities {
				if stringsContains(e.Roles.String(), "tagCreator") {
					hasTC = true
				}
			}
			addF(&r, hasTC, `an entity has role "tagCreator"`)
			r.Pass = allPass(&r)
			return r
		},
	}
}

// ---------- Lesson 10: Unsigned CoRIM wrapper ----------

func lessonCorimWrapper() Lesson {
	return Lesson{
		ID:    "10-corim-wrapper",
		Title: "CoRIM — wrapping CoMIDs (and friends) into one envelope",
		Companion: "docs/10-corim-wrapper.md",
		Concept: `The CoRIM envelope (corim-map, §4) is the outer container. Its
important fields:

  id             (key 0)  — UUID or text, identifies THIS CoRIM
                            (JSON binding: "corim-id")
  tags           (key 1)  — array of CBOR-tagged byte strings, each being a
                            CoMID / CoSWID / CoTL encoded and tagged.
  dependent-rims (key 2)  — optional list of {href, thumbprint} pointing to
                            CoRIMs this one references
  profile        (key 3)  — optional URI/OID for the profile in use
  rim-validity   (key 4)  — optional { not-before, not-after } window
                            (veraison JSON shortens this to "validity")
  entities       (key 5)  — who produced the CoRIM (distinct from CoMID entities)

Note key 1 holds TAGS, not inlined CoMID maps — each CoMID is serialized,
tag-wrapped (tag 506) and then dropped in as a bstr.

────────────────────────────────────────────────────────────
CoRIM entity roles — spec vs veraison JSON
────────────────────────────────────────────────────────────
   spec (CDDL / CBOR)     veraison JSON       CBOR int
   ──────────────────     ─────────────       ────────
   manifest-creator       manifestCreator     1
   manifest-signer        manifestSigner      2

These are DIFFERENT from CoMID entity roles — a manifest-creator sits
in the corim-map entities array; a tag-creator sits in each CoMID's
entities array.

Serialization tags: an UNSIGNED CoRIM is tag(501) over the corim-map.
A SIGNED CoRIM is tag(18) COSE_Sign1 whose payload is a tag(501)
unsigned-corim-map. (There is no longer a separate "signed-corim"
tag number in the current draft — earlier drafts used 502 for this
but it has been removed.)

When VERIFYING a CoRIM, a Verifier walks tags, identifies each by its
CBOR tag number, and routes to a CoMID/CoSWID/CoTL handler.
`,
		Exercise: `Author 'corim.json' with:
   • corim-id = "example.com/my-corim/1"
   • profile   = "http://example.com/profiles/my-profile"
   • rim-validity.not-after set to roughly 30 days from now
   • at least one entity with role "manifestCreator"

Also ship 'comid.json' (reuse your answer from lesson 05 or any valid one —
a stub is provided). The tool will serialize your CoMID into CBOR and
attach it as a tag inside the CoRIM, then round-trip the whole thing
through veraison/corim's Valid().`,
		Scaffold: map[string]string{
			"corim.json": `{
  "corim-id": "TODO",
  "profile": "TODO",
  "validity": { "not-after": "TODO (RFC3339, e.g. 2026-05-17T00:00:00Z)" },
  "entities": [
    { "name": "ACME Ltd.",
      "regid": "https://acme.example",
      "roles": ["TODO-manifestCreator"] }
  ]
}
`,
			"comid.json": `{
  "tag-identity": { "id": "example.com/reuse/1" },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "reference-values": [
      {
        "environment": { "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" } } },
        "measurements": [ { "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] } } ]
      }
    ]
  }
}
`,
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			// Load the learner's CoRIM JSON.
			var meta struct {
				CorimID  string   `json:"corim-id"`
				Profile  string   `json:"profile"`
				Validity struct{ NotAfter string `json:"not-after"` } `json:"validity"`
				Entities []struct {
					Name  string   `json:"name"`
					RegID string   `json:"regid"`
					Roles []string `json:"roles"`
				} `json:"entities"`
			}
			if err := readJSON(path, "corim.json", &meta); err != nil {
				return CheckResult{Findings: []Finding{{Ok: false, Msg: err.Error()}}}
			}
			// Load & encode the CoMID side.
			c, fErr := loadComid(path)
			if fErr != nil {
				return CheckResult{Findings: []Finding{*fErr}}
			}
			cb, err := c.ToCBOR()
			addF(&r, err == nil, "CoMID encodes to CBOR")
			if err != nil {
				return r
			}
			// Build UnsignedCorim programmatically using learner values.
			u := corim.NewUnsignedCorim().SetID(meta.CorimID)
			if meta.Profile != "" {
				u.SetProfile(meta.Profile)
			}
			if meta.Validity.NotAfter != "" {
				if t, err := time.Parse(time.RFC3339, meta.Validity.NotAfter); err == nil {
					u.SetRimValidity(t, nil)
				}
			}
			for _, e := range meta.Entities {
				roles := make([]corim.Role, 0, len(e.Roles))
				for _, rn := range e.Roles {
					if rn == "manifestCreator" {
						roles = append(roles, corim.RoleManifestCreator)
					}
				}
				var reg *string
				if e.RegID != "" {
					reg = &e.RegID
				}
				u.AddEntity(e.Name, reg, roles...)
			}
			u.AddComid(c)
			_ = cb

			addF(&r, u.GetID() == "example.com/my-corim/1",
				`corim-id == "example.com/my-corim/1"`)
			profOK := false
			if u.Profile != nil {
				if v, err := u.Profile.Get(); err == nil {
					profOK = v == "http://example.com/profiles/my-profile"
				}
			}
			addF(&r, profOK, `profile == "http://example.com/profiles/my-profile"`)
			addF(&r, u.RimValidity != nil && u.RimValidity.NotAfter.After(time.Now().AddDate(0, 0, 20)),
				"rim-validity.not-after is > 20 days from now")
			hasMC := false
			if u.Entities != nil {
				for _, e := range u.Entities.Values {
					for _, role := range e.Roles {
						if role == corim.RoleManifestCreator {
							hasMC = true
						}
					}
				}
			}
			addF(&r, hasMC, `an entity has role "manifestCreator"`)
			if err := u.Valid(); err != nil {
				addF(&r, false, "UnsignedCorim.Valid() failed: "+err.Error())
			} else {
				addF(&r, true, "UnsignedCorim.Valid() passes")
			}
			// Round-trip to CBOR
			if _, err := u.ToCBOR(); err != nil {
				addF(&r, false, "ToCBOR failed: "+err.Error())
			} else {
				addF(&r, true, "round-trips to CBOR")
			}
			r.Pass = allPass(&r)
			return r
		},
	}
}

// ---------- Lesson 11: COSE_Sign1 over a CoRIM ----------

func lessonCoseSign() Lesson {
	return Lesson{
		ID:    "11-cose-sign",
		Title: "Signing a CoRIM with COSE_Sign1",
		Companion: "docs/11-cose-sign.md",
		Concept: `A signed CoRIM = COSE_Sign1(payload = unsigned-corim-cbor).

Protected headers in CoRIM (§4.2):

   alg                (1)   — signing algorithm, e.g. ES256 (-7)  [REQUIRED]
   content-type       (3)   — "application/rim+cbor"             [recommended]
   kid                (4)   — key id bytes                       [recommended]

Signer metadata: the current draft defines TWO alternative mechanisms
for conveying signer identity and the validity window. A signed CoRIM
MUST use at least one of them:

   corim-meta        (8)    — CoRIM-specific map carrying
                              { signer: {name, uri}, validity: {nb, na} }
   CWT-Claims       (15)    — standard RFC 9597 CWT claims in a COSE header
                              (iss=1, sub=2, exp=4, nbf=5)

This lesson and the veraison library use the corim-meta form. Newer
deployments may prefer CWT-Claims for alignment with other COSE-signed
artifacts; either is spec-compliant.

The Meta/CWT-Claims data is distinct from per-CoMID entities; it
describes the party that SIGNED the manifest (the RVP), which may be
different from the CoMID tag-creator.

Verification sequence:
   1. Parse the outer tag(18) as COSE_Sign1.
   2. Decode Meta from protected header 8 (or CWT-Claims from header 15).
   3. Look up public key by kid / signer.
   4. Cryptographically verify the signature.
   5. Parse payload as an unsigned-corim (tag 501).
   6. Iterate tags[], dispatch by CBOR tag.
`,
		Exercise: `Edit sign-config.json with a signer name, URI and a validity window.

Then 'check' will:
   - generate a fresh P-256 key pair,
   - build an UnsignedCorim from comid.json (reuses lesson 10 scaffold),
   - sign it to produce signed-corim.cbor,
   - verify the signature round-trip, and
   - validate the Meta matches your sign-config.

Look at the file signed-corim.cbor afterwards with
   cocli corim display --file signed-corim.cbor
to inspect the real output!`,
		Scaffold: map[string]string{
			"sign-config.json": `{
  "signer_name":   "TODO",
  "signer_uri":    "https://example.com/signer",
  "not_before":    "TODO-RFC3339",
  "not_after":     "TODO-RFC3339"
}
`,
			"comid.json": `{
  "tag-identity": { "id": "example.com/sign/1" },
  "entities": [{"name":"ACME","roles":["tagCreator"]}],
  "triples": {
    "reference-values": [
      {
        "environment": { "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.99999" } } },
        "measurements": [ { "value": { "digests": ["sha-256;5Fty9+Fg4cZfztzb8JC2Yv8EuhJpvu3S5WnNn42KPsw="] } } ]
      }
    ]
  }
}
`,
		},
		Check: checkCoseSign,
	}
}

func checkCoseSign(path string) CheckResult {
	r := CheckResult{}
	var cfg struct {
		SignerName string `json:"signer_name"`
		SignerURI  string `json:"signer_uri"`
		NotBefore  string `json:"not_before"`
		NotAfter   string `json:"not_after"`
	}
	if err := readJSON(path, "sign-config.json", &cfg); err != nil {
		return CheckResult{Findings: []Finding{{Ok: false, Msg: err.Error()}}}
	}
	nb, err1 := time.Parse(time.RFC3339, cfg.NotBefore)
	na, err2 := time.Parse(time.RFC3339, cfg.NotAfter)
	addF(&r, cfg.SignerName != "" && cfg.SignerName != "TODO", "signer_name is set")
	addF(&r, err1 == nil, "not_before is a valid RFC3339 timestamp")
	addF(&r, err2 == nil, "not_after is a valid RFC3339 timestamp")
	addF(&r, err2 == nil && na.After(nb), "not_after > not_before")
	if !allPass(&r) {
		r.Pass = false
		r.Hints = []string{`RFC3339 example: "2026-05-17T00:00:00Z"`}
		return r
	}
	c, fErr := loadComid(path)
	if fErr != nil {
		r.Findings = append(r.Findings, *fErr)
		return r
	}
	u := corim.NewUnsignedCorim().SetID("example.com/signing-demo/1")
	u.AddComid(c)
	u.SetProfile("http://example.com/profiles/tutor")

	// Generate an ephemeral ES256 key for this lesson.
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		addF(&r, false, "key gen failed: "+err.Error())
		return r
	}
	signer, err := cose.NewSigner(cose.AlgorithmES256, priv)
	if err != nil {
		addF(&r, false, "cose signer init failed: "+err.Error())
		return r
	}

	meta := corim.NewMeta().SetSigner(cfg.SignerName, &cfg.SignerURI)
	meta.SetValidity(na, &nb)

	sc := corim.SignedCorim{UnsignedCorim: *u, Meta: *meta}
	out, err := sc.Sign(signer)
	addF(&r, err == nil, "SignedCorim.Sign produced bytes")
	if err != nil {
		return r
	}
	// Persist the signed CoRIM and the public key for curious learners.
	dir := path
	if st, e := os.Stat(path); e == nil && !st.IsDir() {
		dir = filepath.Dir(path)
	}
	_ = os.WriteFile(filepath.Join(dir, "signed-corim.cbor"), out, 0o644)
	pubDER, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	_ = os.WriteFile(filepath.Join(dir, "signing-pub.pem"), pubPEM, 0o644)

	// Verify round-trip.
	back := corim.SignedCorim{}
	if err := back.FromCOSE(out); err != nil {
		addF(&r, false, "FromCOSE round-trip failed: "+err.Error())
		return r
	}
	if err := back.Verify(&priv.PublicKey); err != nil {
		addF(&r, false, "signature verify failed: "+err.Error())
		return r
	}
	addF(&r, true, "signature verifies with the generated public key")
	addF(&r, back.Meta.Signer.Name == cfg.SignerName, "Meta.signer.name round-trips")
	r.Pass = allPass(&r)
	if r.Pass {
		r.Hints = []string{
			"Inspect your signed CoRIM:",
			"  go install github.com/veraison/corim/cocli@latest",
			"  cocli corim display --file " + filepath.Join(dir, "signed-corim.cbor"),
		}
	}
	return r
}

// ---------- Capstone ----------

func lessonCapstone() Lesson {
	return Lesson{
		ID:    "capstone",
		Title: "Capstone — a complete signed CoRIM for a fictional device",
		Companion: "docs/capstone.md",
		Concept: `Put it all together. Produce a real signed CoRIM for the fictional
"ACME RoadRunner 2.0" device, with:

  • one reference-triple asserting the sha-256 of BL and PRoT images,
  • one endorsed-triple with a min-svn,
  • one attester-verification-keys entry binding a P-256 key to a UEID,
  • a profile identifier,
  • a 1-year validity window,
  • signed with a fresh key pair (the tool generates one for you).
`,
		Exercise: `Complete device.json using your knowledge from lessons 01–12.
The tool will build + sign + verify and tell you what's missing.`,
		Scaffold: map[string]string{
			"device.json": `{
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
  "verification_key_pem": "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEW1BvqF+/ry8BWa7ZEMU1xYYHEQ8B\nlLT4MFHOaO+ICTtIvrEeEpr/sfTAP66H2hCHdb5HEXKtRKod6QLcOLPA1Q==\n-----END PUBLIC KEY-----",

  "signer_name": "TODO",
  "signer_uri":  "https://acme.example/signer"
}
`,
		},
		Check: checkCapstone,
	}
}

func checkCapstone(path string) CheckResult {
	r := CheckResult{}
	var d struct {
		CorimID         string   `json:"corim_id"`
		Profile         string   `json:"profile"`
		Vendor          string   `json:"vendor"`
		Model           string   `json:"model"`
		ClassOID        string   `json:"class_oid"`
		InstanceUEID    string   `json:"instance_ueid"`
		ReferenceDig    []string `json:"reference_digests"`
		EndorsedMinSVN  uint64   `json:"endorsed_min_svn"`
		VerificationKey string   `json:"verification_key_pem"`
		SignerName      string   `json:"signer_name"`
		SignerURI       string   `json:"signer_uri"`
	}
	if err := readJSON(path, "device.json", &d); err != nil {
		return CheckResult{Findings: []Finding{{Ok: false, Msg: err.Error()}}}
	}

	// Basic "is this filled in" checks.
	addF(&r, d.CorimID != "" && d.CorimID != "TODO", "corim_id is set")
	addF(&r, d.Vendor != "" && d.Vendor != "TODO", "vendor is set")
	addF(&r, d.Model != "" && d.Model != "TODO", "model is set")
	addF(&r, d.EndorsedMinSVN >= 1, "endorsed_min_svn >= 1")
	addF(&r, d.SignerName != "" && d.SignerName != "TODO", "signer_name is set")
	addF(&r, len(d.ReferenceDig) >= 2, "at least 2 reference digests")
	for i, dig := range d.ReferenceDig {
		addF(&r, len(dig) > 12 && dig[:8] == "sha-256;" &&
			!stringsContains(dig, "TODO"),
			fmt.Sprintf("reference_digests[%d] is a real sha-256 value", i))
	}
	if !allPass(&r) {
		r.Pass = false
		return r
	}

	// Build the CoMID.
	c := comid.NewComid().
		SetTagIdentity(d.CorimID+"/comid", 0).
		AddEntity(d.Vendor, nil, comid.RoleTagCreator, comid.RoleCreator)

	classID, err := comid.NewOIDClassID(d.ClassOID)
	if err != nil {
		addF(&r, false, "class_oid invalid: "+err.Error())
		return r
	}
	class := &comid.Class{ClassID: classID}
	class.SetVendor(d.Vendor).SetModel(d.Model)

	ms := comid.NewMeasurements()
	for i, dig := range d.ReferenceDig {
		m, err := comid.NewUintMeasurement(uint64(i))
		if err != nil {
			addF(&r, false, "mkey build failed: "+err.Error())
			return r
		}
		alg, bytesPart, ok := splitDigest(dig)
		if !ok {
			addF(&r, false, "digest parse failed for "+dig)
			return r
		}
		m.AddDigest(alg, bytesPart)
		ms.Add(m)
	}
	c.AddReferenceValue(&comid.ValueTriple{
		Environment:  comid.Environment{Class: class},
		Measurements: *ms,
	})

	// Endorsed triple with min-svn.
	mEnd := comid.MustNewUintMeasurement(uint64(0)).SetMinSVN(d.EndorsedMinSVN)
	c.AddEndorsedValue(&comid.ValueTriple{
		Environment:  comid.Environment{Class: class},
		Measurements: *comid.NewMeasurements().Add(mEnd),
	})

	// Attester verification key bound to instance UEID.
	inst, err := comid.NewUEIDInstance(d.InstanceUEID)
	if err != nil {
		addF(&r, false, "instance_ueid invalid: "+err.Error())
		return r
	}
	k, err := comid.NewPKIXBase64Key(d.VerificationKey)
	if err != nil {
		addF(&r, false, "verification_key_pem invalid: "+err.Error())
		return r
	}
	c.AddAttestVerifKey(&comid.KeyTriple{
		Environment: comid.Environment{Instance: inst},
		VerifKeys:   *comid.NewCryptoKeys().Add(k),
	})

	if err := c.Valid(); err != nil {
		addF(&r, false, "CoMID Valid() failed: "+err.Error())
		return r
	}
	addF(&r, true, "CoMID is structurally valid")

	// CoRIM envelope.
	u := corim.NewUnsignedCorim().
		SetID(d.CorimID).
		SetProfile(d.Profile).
		AddComid(c).
		SetRimValidity(time.Now().AddDate(1, 0, 0), nil)
	if err := u.Valid(); err != nil {
		addF(&r, false, "UnsignedCorim Valid() failed: "+err.Error())
		return r
	}
	addF(&r, true, "UnsignedCorim is structurally valid")

	// Sign with a fresh key.
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	signer, _ := cose.NewSigner(cose.AlgorithmES256, priv)
	meta := corim.NewMeta().SetSigner(d.SignerName, &d.SignerURI)
	meta.SetValidity(time.Now().AddDate(1, 0, 0), nil)
	sc := corim.SignedCorim{UnsignedCorim: *u, Meta: *meta}
	out, err := sc.Sign(signer)
	if err != nil {
		addF(&r, false, "Sign failed: "+err.Error())
		return r
	}
	addF(&r, true, "CoRIM signed to "+fmt.Sprintf("%d bytes", len(out)))

	dir := path
	if st, e := os.Stat(path); e == nil && !st.IsDir() {
		dir = filepath.Dir(path)
	}
	_ = os.WriteFile(filepath.Join(dir, "capstone-signed.cbor"), out, 0o644)

	back := corim.SignedCorim{}
	if err := back.FromCOSE(out); err != nil {
		addF(&r, false, "FromCOSE round-trip failed: "+err.Error())
		return r
	}
	if err := back.Verify(&priv.PublicKey); err != nil {
		addF(&r, false, "Verify failed: "+err.Error())
		return r
	}
	addF(&r, true, "signature verifies")
	r.Pass = allPass(&r)
	if r.Pass {
		r.Hints = []string{
			"You just built a full signed CoRIM. Nice.",
			"Next: try running 'cocli corim display --file " +
				filepath.Join(dir, "capstone-signed.cbor") + "' to see it rendered.",
		}
	}
	return r
}

// splitDigest parses "alg;base64bytes" into (algID, bytes, ok).
func splitDigest(s string) (uint64, []byte, bool) {
	i := indexOf(s, ";")
	if i < 0 {
		return 0, nil, false
	}
	alg := s[:i]
	var algID uint64
	switch alg {
	case "sha-256":
		algID = swid.Sha256
	case "sha-384":
		algID = swid.Sha384
	case "sha-512":
		algID = swid.Sha512
	default:
		return 0, nil, false
	}
	raw, err := base64Decode(s[i+1:])
	if err != nil {
		return 0, nil, false
	}
	return algID, raw, true
}

func base64Decode(s string) ([]byte, error) {
	return b64std.StdEncoding.DecodeString(s)
}
