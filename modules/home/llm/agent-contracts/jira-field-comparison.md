# Jira field comparison

The independent engine implements the accepted Jira-shaped model. Jira sync and exact
REST payload serialization are out of scope. Jira configurations differ; a site's
field/create metadata remains authoritative for an eventual adapter.

| Jira concept | Engine model | Difference |
|---|---|---|
| Issue key | `key` | Independent stable keys; existing values are preserved, not forcibly renumbered. |
| Numeric issue ID | None | Engine identity uses the stable key; runID/executionID are not issue IDs. |
| Issue type | `issuetype` | Epic, Story, Sub-task only. |
| Summary / description | `summary`, `description` | Description is text, not Jira REST v3 Atlassian Document Format. |
| Parent | `parent` | Hierarchy validated independently from blocking and run supervision. |
| Status | `status` | Template-declared names/categories and guarded transitions. |
| Status category | Template status declaration | To Do, In Progress, Done; not an actor execution state. |
| Issue links | `issuelinks` | Simplified typed key links: blocks, is blocked by, relates to. Not exact REST link objects. |
| Acceptance criteria | `acceptanceCriteria` | Explicit engine extension with stable IDs; not a universal Jira system field. |
| Assignee / reporter / creator | No Jira account fields | Actor assignments/executions are separate engine records. |
| Priority, labels, dates, resolution | Not implemented | Not silently inferred from ordering or execution outcomes. |
| Components, versions, sprints, rank, estimates | Not implemented | Source revisions/resource budgets are not release versions or story points. |
| Comments, changelog, votes, watchers, worklogs | Not implemented | No activity/transcript journal is introduced. |
| Attachments/security schemes | Not implemented | Artifact refs and engine capabilities are not Jira attachment/account-permission entities. |

Work-item records contain no node, skill, process, run or execution fields. See
[work-item shape](work-item.template.yaml), [run shape](workflow-run.template.yaml),
[execution shape](execution.template.yaml) and [engine contract](ENGINE.md).
Historical runtime state/recordRef/parentDir fields are not Jira issue fields.
The retired runtime is not a supported orchestration path; its existing records
are preserved without migration or reinterpretation.

Standard references inspected during the design:

- [Jira issue/work types](https://support.atlassian.com/jira-cloud-administration/docs/what-are-issue-types/)
- [REST issue fields](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-fields/)
- [REST issues/create metadata](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issues/)
- [Published OpenAPI](https://dac-static.atlassian.com/cloud/jira/platform/swagger-v3.v3.json)
