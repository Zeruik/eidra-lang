# Eidra examples · workflow v1

Use the project skill in [eidra-contracts](../.agents/skills/eidra-contracts/SKILL.md). The baseline needs no agent or model. Run the CLI from the chosen workspace using explicit relative paths. Keep intentional negative examples and the two incomplete contracts in review intact unless a task explicitly changes those fixtures.

Approved synthetic examples may be evaluated with the reference engine or VM. Inspect diagnostics, replay a failing call in a new file, apply an authorized implementation change and independently audit the new receipt. Review ID, domain, guard and test changes separately. The bytecode contains source. Do not send source elsewhere or load arbitrary tooling from an untrusted workspace.
