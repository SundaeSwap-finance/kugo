# Test fixtures

## UTxOs with no script: no_script.json

`no_script.json` holds two test fixtures of UTxOs, without a script attached:

| Index | `"script"` field | Use-case                                                            |
| ----- | ---------------- | ------------------------------------------------------------------- |
| 0     | `null`           | Kupo `v2.10.0+` with `resolve_hashes` flag                          |
| 1     | Absent           | Kupo pre-`v2.10.0`, or post-`v2.10.0` without `resolve_hashes` flag |


## Resolved script & datum hashes: resolved_hashes.json

`resolved_hashes.json` holds three test fixtures of UTxOs related to Kupo
resolving datum and script hashes:

| Index | UTxO has inline datum | UTxO has reference script | `"script"` field | `"datum"` field | Use-case                                                            |
| ----- | --------------------- | ------------------------- | ---------------- | --------------- | ------------------------------------------------------------------- |
| 0     | Yes                   | Yes                       | Present          | Present         | Kupo `v2.10.0+` with `resolve_hashes` flag                          |
| 1     | No                    | No                        | `null`           | `null`          | Kupo `v2.10.0+` with `resolve_hashes` flag                          |
| 2     | Yes                   | No                        | Absent           | Absent          | Kupo pre-`v2.10.0`, or post-`v2.10.0` without `resolve_hashes` flag |


