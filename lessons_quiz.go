package main

// ---------- Lesson 01: RATS basics ----------

func lessonRATS() Lesson {
	items := []QuizItem{
		{
			ID: "q1",
			Question: "In the RATS architecture (RFC 9334), which role actually MEASURES " +
				"itself and produces the signed claims (Evidence) about its own state?",
			Answer: "? one of: attester | verifier | relying-party | endorser",
		},
		{
			ID: "q2",
			Question: "After the Verifier appraises Evidence and issues an Attestation Result, " +
				"which role is the intended CONSUMER of that Result and uses it to make a " +
				"trust / policy decision (e.g. 'should I hand this device a secret?')?",
			Answer: "? one of: attester | verifier | relying-party | endorser",
		},
		{
			ID: "q3",
			Question: "A CoRIM is a transport for supplier-supplied data that a Verifier uses " +
				"as the BASIS OF COMPARISON when appraising Evidence. Which pair of artifact " +
				"types does a CoRIM primarily carry?",
			Answer: "? one of: evidence | reference-values-and-endorsements | attestation-result | policy",
		},
		{
			ID: "q4",
			Question: "When a CoRIM is SIGNED, the outer cryptographic envelope is a standard " +
				"COSE single-signer structure. What is its name?",
			Answer: "? one of: JWS | COSE_Sign1 | PKCS7 | plain-cbor",
		},
		{
			ID: "q5",
			Question: "A CoRIM's 'tags' array carries zero or more CoMID, CoSWID and/or CoTL " +
				"documents (each tagged with its CBOR tag). Does a CoMID therefore live INSIDE " +
				"a CoRIM?",
			Answer: "? yes | no",
		},
		{
			ID: "q6",
			Question: "A supplier ships a CoRIM that says 'the SHA-256 of firmware image BL " +
				"for RoadRunner v2 is 0x…'. When the Verifier compares Evidence against this " +
				"value, which RATS artifact CATEGORY is that digest?",
			Answer: "? one of: evidence | reference-values | endorsements | attestation-result",
		},
	}
	expected := map[string]string{
		"q1": "attester",
		"q2": "relying-party",
		"q3": "reference-values-and-endorsements",
		"q4": "COSE_Sign1",
		"q5": "yes",
		"q6": "reference-values",
	}
	hints := []string{
		"A CoRIM is wrapped in a COSE_Sign1 (RFC 9052) when signed.",
		"The Relying Party never sees Evidence directly — only the Attestation Result.",
		"Reference Values are the 'expected / golden' values; Endorsements are supplier claims that AUGMENT evidence.",
	}
	return Lesson{
		ID:    "01-rats",
		Title: "RATS — roles & artifacts (the big picture)",
		Companion: "docs/01-rats.md",
		Concept: `Remote ATtestation procedureS (RATS, RFC 9334) defines a vocabulary
for talking about "is this device trustworthy?" at a distance.

The four principal roles:

  • Attester     — the thing being evaluated. Produces EVIDENCE about itself.
  • Verifier     — receives Evidence, consults Reference Values + Endorsements,
                   and issues an ATTESTATION RESULT.
  • Relying Party— consumes the Attestation Result to make a policy decision.
  • Endorser / Reference Value Provider — supplies the "golden values" the
                   Verifier compares Evidence against.

CoRIM sits in the Endorser/RVP position: it's the *format* that lets a
supplier ship Endorsements and Reference Values to a Verifier.

Key distinction:

  Evidence          — measured at run-time by the Attester.
  Reference Values  — expected values, supplied out-of-band (CoRIM!).
  Endorsements      — supplier claims that augment Evidence (e.g. "this
                      instance's attest key is X, trust it").
  Attestation Result— the Verifier's verdict.

A CoRIM carries one or more tagged documents:
   CoMID  — Concise Module Identifier (describes a module + triples)
   CoSWID — Concise Software Identifier (RFC 9393)
   CoTL   — Concise Tag-List (enumerates the tag IDs of the CoMIDs/CoSWIDs
            that belong together in a release bundle)
all wrapped in a CoRIM envelope, optionally signed with COSE_Sign1.
(Note: CoTS — Concise Trust-anchor Store — is a related but separate
draft and is NOT one of the documents carried by a base CoRIM.)
`,
		Exercise: `Open questions.json. For each item, replace the "answer" field
(which starts with "?") with the correct choice from the options listed.
Leave "id" and "question" untouched.

Then run:  corim-tutor check 01-rats`,
		Scaffold: map[string]string{
			"questions.json": renderQuiz(items),
		},
		Check: func(path string) CheckResult { return checkQuiz(path, expected, hints) },
	}
}

// ---------- Lesson 02: CBOR & COSE primer ----------

func lessonCBORCOSE() Lesson {
	items := []QuizItem{
		{
			ID: "q1",
			Question: "CBOR tag numbers (the number that appears before the parentheses " +
				"in diagnostic notation, e.g. the 37 in `37(h'…')`) attach a SEMANTIC " +
				"hint to a value. Which tag number is IANA-registered for a UUID byte " +
				"string? (Answer as an integer.)",
			Answer: "? integer",
		},
		{
			ID: "q2",
			Question: "The CoRIM draft reserves a block of CBOR tag numbers (501-508) for " +
				"its own document types. Which tag number identifies the `unsigned-corim-map` " +
				"— the payload that sits INSIDE the COSE_Sign1 when a CoRIM is signed, and " +
				"that is used standalone (as the outermost tag) when a CoRIM is conveyed " +
				"unsigned? (Answer as an integer — not 18; 18 is the COSE_Sign1 tag itself.)",
			Answer: "? integer",
		},
		{
			ID: "q3",
			Question: "Within the same CoRIM tag block, which tag number wraps a CoMID " +
				"payload so it can be stored as a tagged byte string inside the CoRIM's " +
				"'tags' array? (Answer as an integer.)",
			Answer: "? integer",
		},
		{
			ID: "q4",
			Question: "COSE_Sign1 messages themselves are tagged at the CBOR layer so a " +
				"decoder knows what structure to expect. Per RFC 9052, what CBOR tag " +
				"number identifies a COSE_Sign1? (Answer as an integer.)",
			Answer: "? integer",
		},
		{
			ID: "q5",
			Question: "In a COSE protected-header map, header parameters are keyed by " +
				"small integers (called 'labels'), not strings. Which integer label is " +
				"assigned to the 'alg' (signing algorithm) parameter in RFC 9052? " +
				"(Answer as an integer.)",
			Answer: "? integer",
		},
		{
			ID: "q6",
			Question: "Which integer label in the same COSE protected-header map is " +
				"assigned to the 'kid' (key identifier) parameter? (Answer as an integer.)",
			Answer: "? integer",
		},
		{
			ID: "q7",
			Question: "Once you unwrap the COSE_Sign1, the payload decodes to a CBOR-tagged " +
				"map (tag 501 — an `unsigned-corim-map`). One of that map's fields is called " +
				"'tags' and carries the CoMID / CoSWID / CoTL children. Is that field an ARRAY?",
			Answer: "? yes | no",
		},
	}
	expected := map[string]string{
		"q1": "37",
		"q2": "501",
		"q3": "506",
		"q4": "18",
		"q5": "1",
		"q6": "4",
		"q7": "yes",
	}
	hints := []string{
		"CoRIM's IANA CBOR tag registrations live in the draft's IANA Considerations section.",
		"COSE common header parameter labels are listed in RFC 9052 §3.1 Table 2.",
		"UUID as a CBOR tag is IANA-registered (see RFC 8949 §3.4 and iana cbor-tags).",
	}
	return Lesson{
		ID:    "02-cbor-cose",
		Title: "CBOR & COSE — the wire format under CoRIM",
		Companion: "docs/02-cbor-cose.md",
		Concept: `CoRIM is a CBOR (RFC 8949) document signed with COSE (RFC 9052).

────────────────────────────────────────────────────────────
CBOR in 60 seconds
────────────────────────────────────────────────────────────
CBOR is a binary equivalent of JSON with richer types (byte strings,
tagged values, maps with non-string keys, …).

"Major type" vs "tag number" — these are two DIFFERENT things and the
confusion trips everyone up on first read:

  • MAJOR TYPE is a 3-bit category at the start of every CBOR value that
    says "this is an integer / byte string / array / map / tagged value
    / …". There are only 8 major types (0-7). You will rarely name
    them explicitly.

  • A TAG NUMBER is a separate non-negative integer that gets attached
    to a value via major type 6 ("tagged value"). Tags add SEMANTICS
    on top of the raw structure — they turn a byte string into a UUID,
    or a map into a "signed CoRIM", etc. These are the numbers CoRIM
    cares about.

In CBOR diagnostic notation, when you see something like:

      37(h'550e8400-e29b-41d4-a716-446655440000')
      ^^                                          <- TAG NUMBER (37 = UUID)
         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  <- the tagged value

the number in front of the parentheses is the TAG NUMBER / TAG ID.

Common tag numbers you will meet in CoRIM:
      32   URI
      37   UUID
      18   COSE_Sign1 (the signed-corim wrapper — a signed CBOR payload)
      501  unsigned-corim-map (the CoRIM payload itself, signed or not)
      505  CoSWID
      506  CoMID
      508  CoTL  (Concise Tag-List — *not* CoTS; CoTS is a separate draft)

Note: some earlier CoRIM drafts used tags 500 (unsigned) and 502
(signed); the current draft consolidates on 501 for the payload and
reuses the standard COSE_Sign1 tag 18 for the signed wrapper. There
is no longer a dedicated "signed-corim" tag number.

────────────────────────────────────────────────────────────
COSE in 60 seconds
────────────────────────────────────────────────────────────
  • COSE_Sign1 = [ protected_headers, unprotected_headers,
                   payload, signature ]
  • A whole COSE_Sign1 value is wrapped in CBOR tag 18.
  • Protected headers are a CBOR MAP whose keys are small integers
    (the "header labels"). Common labels:
        1   alg          e.g. -7 = ES256
        3   content-type e.g. "application/rim+cbor"
        4   kid          key identifier
        8   corim-meta   CoRIM-specific: signer info + validity

Full tables for header labels (RFC 9052) and algorithm integers
(RFC 9053) are in the companion reference above.

────────────────────────────────────────────────────────────
Shape of a signed CoRIM
────────────────────────────────────────────────────────────
   tag(18)  COSE_Sign1
       payload = tag(501) unsigned-corim-map
                  ├─ id (uuid or text)
                  ├─ tags (array of tagged CoMID/CoSWID/CoTL bytes)
                  ├─ dependent-rims
                  └─ profile

An *unsigned CoRIM* drops the COSE wrapper and is just tag(501)
directly — the payload map itself is identical in both cases.
`,
		Exercise: `This is a quiz — all answers are in the companion reference doc.
Open questions.json and fill in each "answer".

IMPORTANT:
  • For integer answers, write a JSON number (e.g. 42) — NOT a string.
  • When a question asks for a "tag" / "tag ID" / "tag number", that's
    the integer in the left-hand column of the tag tables in the
    reference doc.

Then run:  corim-tutor check 02-cbor-cose`,
		Scaffold: map[string]string{
			"questions.json": renderQuiz(items),
		},
		Check: func(path string) CheckResult {
			r := CheckResult{}
			// Allow numeric answers: re-read raw to coerce numbers into strings.
			b, _, err := readFile(path, "questions.json")
			if err != nil {
				return CheckResult{Findings: []Finding{{Ok: false, Msg: err.Error()}}}
			}
			var raw []struct {
				ID       string      `json:"id"`
				Question string      `json:"question"`
				Answer   interface{} `json:"answer"`
			}
			if err := jsonUnmarshal(b, &raw); err != nil {
				return CheckResult{Findings: []Finding{{Ok: false, Msg: "invalid JSON: " + err.Error()}}}
			}
			items := make([]QuizItem, 0, len(raw))
			for _, it := range raw {
				items = append(items, QuizItem{ID: it.ID, Question: it.Question, Answer: anyToStr(it.Answer)})
			}
			return runQuizItems(items, expected, hints, &r)
		},
	}
}

// ---------- Lesson 12: Profiles ----------

func lessonProfiles() Lesson {
	items := []QuizItem{
		{
			ID: "q1",
			Question: "What is the purpose of a CoRIM 'profile'? (It defines the rules that " +
				"restrict and/or extend the base CoRIM for a particular attestation ecosystem — " +
				"e.g. Arm PSA, Arm CCA, TPM-DICE.)",
			Answer: "? one of: extend-or-narrow-corim | encrypt-the-payload | add-a-signature | compress-the-cbor",
		},
		{
			ID: "q2",
			Question: "A profile is identified on the wire by ONE of two forms. Which?",
			Answer: "? one of: uri-or-oid | integer-only | uuid-only | free-text-only",
		},
		{
			ID: "q3",
			Question: "The profile identifier field appears in which CBOR map of the " +
				"document — the outer corim-map, a per-CoMID map, the COSE header, or the CoTL map?",
			Answer: "? one of: corim-map | comid-map | cose-header | cotl-map",
		},
		{
			ID: "q4",
			Question: "If a Verifier receives a signed CoRIM whose profile it does NOT " +
				"recognize / support, what is the required behaviour per the draft?",
			Answer: "? one of: accept-silently | reject | transform-to-default | log-and-accept",
		},
	}
	expected := map[string]string{
		"q1": "extend-or-narrow-corim",
		"q2": "uri-or-oid",
		"q3": "corim-map",
		"q4": "reject",
	}
	hints := []string{
		"See the 'profile' field in the unsigned-corim-map (key 3) and the ValidProfile() helper in veraison/corim.",
		"Rejecting unknown profiles is the PRIMARY safety mechanism that stops an endorsement from one ecosystem being mis-applied to another.",
	}
	return Lesson{
		ID:    "12-profiles",
		Title: "Profiles — how CoRIM is extended for specific ecosystems",
		Companion: "docs/12-profiles.md",
		Concept: `A CoRIM *profile* narrows or extends the base syntax for a given
attestation ecosystem (PSA, CCA, TPM, Confidential Containers, DICE, …).

A profile is identified by either:
  • an absolute URI, or
  • an OID (CBOR tag 111).

The profile field lives in the unsigned-corim map under key 3 (see the
spec's corim-map). A Verifier refuses CoRIMs whose profile it does not
understand — this is the primary safety mechanism against mis-applying an
endorsement from one ecosystem to another.

Profile designers typically:
  1. Pick/assign a profile identifier.
  2. Define new CoMID "extensions" (additional measurement-values-map fields)
     registered under profile-scoped CBOR integer keys.
  3. Specify which triples are mandatory/optional.
  4. Ship a spec document so Verifiers know how to interpret extensions.

Examples in the wild:
  http://arm.com/psa/iot/1              Arm PSA
  http://arm.com/cca/ssd/1              Arm Confidential Compute Architecture
  tag:github.com,2023:veraison/profiles/tpm-dice  TPM-DICE (draft)
`,
		Exercise: `Open questions.json and replace each "answer" starting with "?" with the
correct choice from the options listed in the question.

Then run:  corim-tutor check 12-profiles`,
		Scaffold: map[string]string{
			"questions.json": renderQuiz(items),
		},
		Check: func(path string) CheckResult { return checkQuiz(path, expected, hints) },
	}
}

// strQ quotes a string for display.
func strQ(s string) string {
	s = trimString(s)
	if s == "" {
		return `""`
	}
	return `"` + s + `"`
}

func trimString(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n') {
		s = s[:len(s)-1]
	}
	return s
}

