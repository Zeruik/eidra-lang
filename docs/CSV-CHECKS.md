# Catalogue development checks

Tested source `58431e27b7c9d76b5a4dcc3b142954ec4f9b68a6` against 0.16.0-alpha.1 (`1b531f2236106eab6373270a95fb232378db945a`). This checkpoint adds no release tag. The license remains personal local evaluation under LICENSE.

* Windows amd64 ZIP SHA-256 `74d95525d09a75f20582b31f72bc3fa3f175edbb3530436cf22cbfe561f8de2d`
* Linux amd64 tar.gz SHA-256 `789cf3e0eb3a12eb977559fb9adbc1eaeabf389d60934e30234fde0bae2c9e00`

Two source roots produced identical archives. The 302 source files, manifest entries, binary hashes, prior license, Go notices and artwork were checked. A pattern scan covered packaged files and decompressed debug sections. Embedded and supplemental CycloneDX 1.5 documents passed local schema validation with invalid SPDX, hash and format controls. No new runtime dependencies. This does not establish absence of vulnerabilities or private data.

Windows ran go vet and go test, then qa/catalogue.py, qa/installed.py and qa/migration.py on the extracted package. VS Code 1.135.0 passed qa/csv.test.js in isolated profiles with both the development and packaged executables. See [editor observations](csv-host.json). [Native Linux job](https://github.com/Zeruik/eidra-lang/actions/runs/52437385445) checked package hashes, rebuilt both binaries identically with Go 1.27.5, ran Go tests and the same three Python checks. Temporary CI commit `850af672244f4ba40d9d82830eb4369a65b17231`. Anonymous retrieval matched the Linux staging archive only. No release assets were created.

Both platforms upgraded and rolled back. The old freight image executed and rebuilt byte-for-byte. The old tool rejected the new catalogue image. Python csv supplied independent expected values for 32 rows. Both engines rejected the column swap in the title assertion even though three rows remained. Five location checks included an astral character and CRLF. Invalid source bytes gave E1001. The first allocation test accidentally reused assertion IDs (E1206). Replacing repeated labels with conditional returns reached E2002 as intended.

CSV syntax validation precedes domain checks. The shared primitive remains outside the finite proof profiles (`register.load` gave `proof_unknown`). Next integration target is preserving logical row context for application errors such as invalid years, without exposing field contents. Windows public download, tagged source archives and release-level checks remain pending a larger integration.
