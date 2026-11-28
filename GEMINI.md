# Project Instructions

- **PR Descriptions:** NEVER include "Co-authored-by" tags, and NEVER mention AI, agents, or automated tools in pull request descriptions, commit messages, or any generated text. The work must appear entirely human-authored.

## Google API Safety & Anti-Ban Protection Rules

To prevent Google account lockouts, API key revocation, rate-limiting throttling, or policy violation bans:

1. **Loop Prevention & Runaway Call Throttling:**
   - **Hard Stop on Repetitive Failures:** Never retry an identical failing command, build step, or edit more than 2-3 times without changing strategy. Repeated identical failures burn API quotas and trigger automated abuse detection.
   - **Bounded Execution:** Always respect turn limits (`maxSessionTurns`) and bounded sub-agent turns (`max_turns`). Never initiate infinite polling loops or continuous automated triggers without backoff.
   - **Batch Pacing:** Avoid launching high-frequency burst requests or excessive parallel sub-agents that exhaust RPM (requests per minute) or TPM (tokens per minute) quotas.

2. **Defensive Engineering Protocols (AUP & Content Filter Safety):**
   The project implements security isolation, sandboxing, and policy enforcement. To prevent Google's automated safety filters from misinterpreting defensive security code as offensive attacks:
   - **Strict Defensive Lexicon:** Never use offensive security terms in prompts, code comments, or test names.
     - *Prohibited:* `exploit`, `attack payload`, `bypass`, `hack`, `jailbreak`, `breakout`, `pentest`.
     - *Mandatory equivalents:* `malformed fixture`, `boundary test vector`, `negative control`, `isolation containment check`, `conformance assertion`, `policy enforcement`.
   - **Quarantine of Test Fixtures:** Never paste or embed raw, hostile, or malformed payloads into chat prompts or code files. All binary, network, or malformed test inputs must reside in `testdata/` files on disk. The agent writes pure Go test code loading fixtures via `os.ReadFile` and asserting `assert.ErrorIs(t, err, ErrPermissionDenied)`.
   - **Synthetic In-Memory Testing:** All negative security controls must run against local in-memory mocks, loopback listeners (`127.0.0.1`), and synthetic ad-hoc TLS/DNS certificates. Never target external networks or initiate outbound scanning.
   - **Context Hygiene:** Never dump entire raw reverse-engineering notes or binary packet dumps into prompt context. Refer strictly to Go interfaces, ADR architectural schemas, and typed contracts.

3. **Authentication & Credential Integrity:**
   - **Secret Protection:** Never echo, log, display, or commit API keys (`GEMINI_API_KEY`), bearer tokens, or cloud service credentials.
   - **Account Conflict Safeguard:** When authenticating via personal Google Accounts, ensure `GOOGLE_CLOUD_PROJECT` and `GOOGLE_CLOUD_PROJECT_ID` are unset to prevent enterprise entitlement mismatches and authentication lockouts.
