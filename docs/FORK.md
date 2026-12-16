# Differences from upstream

This fork starts at upstream `main` commit `e9d4217e`. Each commit message names the upstream pull
request it comes from; commits marked "Reworked" differ from that pull request.

## Database migrations

Upstream ends at migration `0039` at that commit. This fork adds:

| Migration | Upstream pull request |
| --- | --- |
| `0040_chat_bridge_approval_send_attempts` | 1455, plus a retry counter |
| `0041_task_scope_exact_host` | 1501 |
| `0042_llm_profile_request_timeout` | 1566 |
| `0043_finding_archive` | 1570 |
| `0044_task_template_goals` | 1577 |
| `0045_task_credential_target_source` | 1170 |

The numbers have to be contiguous, and the panel refuses a database whose applied migrations do not
match the files. Upstream will use `0040` and later for other changes. So:

- Do not point an upstream image at a database this fork has migrated, or the other way round.
- When merging upstream, give the incoming migrations the next free numbers here. Never rename one
  that a database has already applied.
- Back up the database and `keys/` before the first start of this fork on existing data.

## Upstream pull requests not taken

As of 2026-12-16. The reasons come from reading the code or the upstream review of it; a later revision
of a pull request may have fixed them.

| Pull request | Reason |
| --- | --- |
| 965, 1035, 1116, 1345 | Superseded by 1438, which mounts only the task's own directory |
| 910 | 1219 solves the same problem with less code |
| 1499, 1371, 1339 | Superseded by 1581 and 1546; already covered on `main` |
| 1096, 1105 | Deletes hooks and config keys from a recovered repository, which destroys evidence, and a symlink in `.git` stops every command |
| 976 | Opens egress to 19 public hosts by default, and fails open on a database error |
| 936 | Requests to the search URL can reach metadata and loopback addresses; proxy passwords can leak in errors |
| 1506 | A model may approve file access, and a revoked grant stays active in an open shell |
| 1582 | An automatic approval can later count as an operator's approval |
| 1001 | Can bind traffic to another task's finding |
| 1173 | Calls under the risk score skip the model review |
| 1174, 1379, 1380 | Open consistency problems between the verdict or pause and the stored data |
| 1372, 1373 | Open limits on source checks and memory for UDP egress |
| 1567 | Lets an agent ask to close findings; the panel already does this in bulk |
| 1377, 1390, 1402 | Many unrelated changes in one branch, with known defects |
| 1312, 1313, 1314, 1472, 1473, 1474, 1544 | Internal UI refactoring without a visible change |
| 1512, 1545, 1569 | Arabic and right-to-left layout; the Arabic file is incomplete and no other locale needs it |
| 1548, 1549 | Indonesian command help and documentation |
| 889, 974, 997, 1163 | No description of the change |
| 731, 732, 1151, 1152, 1153, 1114, 1115 | Large new products (quantum, telemetry, bug bounty, S3) unrelated to the fixes |
| 905, 1010, 1037, 1042, 1065, 1082, 1107, 1108, 1160, 1186, 1414, 1436, 1543, 1576, 1586 | Optional features with unresolved review comments, conflicts or an extra external service |
