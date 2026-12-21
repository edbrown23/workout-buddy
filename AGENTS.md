# Working agreement

Work directly on main. Keep each change scoped to one approved feature.

1. Before writing any application or prototype code, commit the full roadmap and a Markdown plan for every known feature in plans/. Give new features their own numbered plan before coding.
2. Commit and push documentation separately. Ask Eric to review the roadmap and explicitly approve the relevant plan. Draft plans do not authorize implementation.
3. Mark the plan Approved, then In Progress when work starts. Track completed tasks. Pause for agreement on material design changes and revise the plan before implementing them.
4. Test the acceptance criteria, demonstrate the feature and explain any limitations. Leave all implementation changes uncommitted through review and revisions.
5. Only after Eric explicitly accepts the completed feature, mark it Complete, record verification and commit the implementation and plan together. Push to the edbrown23/workout-buddy main branch. The repository is public, so check for private data first. Verify the remote commit. Repeat for the next approved plan.

Use conventional commits such as "docs: plan 001 - workout prototype" and "feat: 001 - implement workout prototype". Review staged changes and exclude unrelated edits, secrets, personal logs, exports and database dumps. Use synthetic fixtures.

Favor Go standard library and minimal dependencies. Optimize for one-handed mobile use. Protect historical records from configuration changes. Test persistence, imports and sync failures. Keep documentation current and surface tradeoffs before making consequential changes.
