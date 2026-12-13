# Post-M5 adoption roadmap

The [assurance status](docs/current-assurance-status.md) is canonical for capabilities and authority tiers. The [pilot record](docs/pilot-validation-plan.md) is canonical for the adoption gate. M0–M5 are complete as a foundation; the post-M5 adoption decision is **Pivot**, not Proceed.

| When | Work | Exit evidence |
| --- | --- | --- |
| Completed | The first synthetic GitHub App pilot exercised a passing PR, a failing PR blocked by protection and a delayed-evidence reevaluation. [#70](https://github.com/kefyusuf/assurectl/pull/70) landed onboarding and example fixes. | ADVISORY feasibility observed. About 90 minutes with guidance did not meet the 60-minute unaided target. |
| Now | Repeat the self-hosted pilot with an unaided operator. [#71](https://github.com/kefyusuf/assurectl/issues/71) | First useful receipt within 60 minutes from guide start, without an undocumented required step; record assistance and blockers, exercise all three cases, and verify blocked merges in the disposable consumer. |
| Separate workstream | Track the authority design decision in [#69](https://github.com/kefyusuf/assurectl/issues/69). | Keep the authority tier explicit; do not present an ADVISORY success as authoritative provenance. |
| After the adoption gate | If the repeat pilot records **Proceed**, prepare a small public demo and consider technical feedback channels. | A reviewer can reproduce the workflow from the guide. Managed infrastructure remains outside this roadmap unless a new decision authorizes it. |

Record the decision as **Proceed**, **Pivot**, or **Stop** using the pilot plan. Measure the first useful receipt separately from any later successful check. Do not broaden the pilot scope to meet the criteria. Keep credentials, private URLs and real repositories out of any published pilot transcript.
