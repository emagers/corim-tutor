package main

import "fmt"

func cmdTooling() {
	fmt.Print(`CoRIM Tooling Ecosystem
═══════════════════════════════════════════════════════════════

◆ CLI tools
  cocli            (Go)   The reference CLI from the Veraison project.
                          Create / sign / verify / display CoRIM, CoMID, CoTS, CoSWID.
                          Install: go install github.com/veraison/corim/cocli@latest
                          Docs:    https://github.com/veraison/corim/tree/main/cocli
  corim-tool       (Rust) Alternative CLI built on corim-rs.
                          Repo:    https://github.com/veraison/corim-tool
  gen-corim        (Go)   Generate endorsement CoRIMs from PSA/CCA Evidence tokens.
                          Repo:    https://github.com/veraison/gen-corim

◆ Libraries
  github.com/veraison/corim          CoRIM + CoMID manipulation (Go)
  github.com/veraison/swid           CoSWID types used by CoRIM
  github.com/veraison/go-cose        COSE_Sign1 signing/verification
  veraison/corim-rs (Rust)           Rust equivalent

◆ Verifier / service
  Veraison                           Open-source attestation verifier that consumes
                                     CoRIMs as endorsement/reference-value input.
                                     Repo:  https://github.com/veraison/services

◆ VSCode / IDE support
  There is no dedicated VSCode CoRIM extension today. Practical setup:
    1. Author CoRIM/CoMID as JSON using veraison's JSON schema:
         https://github.com/veraison/corim/tree/main/comid/schema
       In .vscode/settings.json:
         {
           "json.schemas": [
             { "fileMatch": ["**/*.comid.json"],
               "url": "https://raw.githubusercontent.com/veraison/corim/main/comid/schema/comid-json-schema.json"}
           ]
         }
    2. Inspect CBOR with one of: "CBOR" (by pipe01), "Hex Editor" + cbor.me, or
       pipe through 'cocli comid display --file foo.cbor'.
    3. Use 'Run on Save' / tasks.json to invoke 'cocli comid create' on save.

◆ CI/CD (GitHub Actions) — minimal pipeline
  jobs:
    corim:
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4
        - uses: actions/setup-go@v5
          with: { go-version: '1.22' }
        - run: go install github.com/veraison/corim/cocli@latest
        - name: Build CoMIDs
          run: |
            for f in endorsements/*.comid.json; do
              cocli comid create --template "$f" --output-dir build/
            done
        - name: Build & sign CoRIM
          run: |
            cocli corim create --template corim.json \
              --comid-dir build/ --output corim.cbor
            cocli corim sign --file corim.cbor \
              --key ${{ secrets.CORIM_SIGNING_JWK }} \
              --meta meta.json --output corim-signed.cbor
        - name: Verify round-trip
          run: cocli corim verify --file corim-signed.cbor \
                                   --key public.jwk
        - uses: actions/upload-artifact@v4
          with: { name: signed-corim, path: corim-signed.cbor }

◆ Other useful resources
  draft-ietf-rats-corim    The spec itself.
  draft-ietf-rats-ar4si    Attestation Results for Secure Interactions.
  RFC 9334                 RATS Architecture.
  RFC 9393                 CoSWID.
  RFC 9052 / 9053          COSE.

Tip: This tutor is *complementary* to cocli — once you finish the lessons, your
produced CBOR files can be fed directly into 'cocli corim display' to cross-check.
`)
}
