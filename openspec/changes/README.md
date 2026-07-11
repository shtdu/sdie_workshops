# Changes

Create one narrow, reviewable folder per feature slice:

```bash
openspec new change <change-id>
openspec status --change <change-id>
```

Use a kebab-case change id such as `repo-release-filter` or
`issue-label-bulk-edit`. Follow the `sdie-driven` artifact order reported by
OpenSpec and keep executed evidence in the change's `verification.md`.
