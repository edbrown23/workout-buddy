# Working agreement

Work directly on main. Keep each change scoped to one approved feature.

There are two approval gates: the committed plan before work starts, and the push after work is done.

1. Before writing any application or prototype code, write a numbered Markdown plan for the feature in plans/, add it to the roadmap and commit both separately from any code. Do not push.
2. Ask Eric to review the committed plan and explicitly approve it. Commit any requested revisions before asking again. Draft plans do not authorize implementation.
3. Once approved, mark the plan Approved, then In Progress when work starts. Commit implementation work as it is completed without asking. Track completed tasks. Pause for agreement on material design changes and commit the revised plan before implementing them.
4. Test the acceptance criteria, record verification in the plan, mark it Complete and commit. Demonstrate the feature, explain any limitations and list the unpushed commits. Commit review revisions as they are made.
5. Never push without Eric's explicit approval. Pushing to main deploys the live app, and the repository is public, so check every unpushed commit, not just the final state, for private data before asking. Approval covers the commits listed; ask again if more are added. Push to the edbrown23/workout-buddy main branch and verify the remote commit. Repeat for the next approved plan.

Use conventional commits such as "docs: plan 001 - workout prototype" and "feat: 001 - implement workout prototype". Review staged changes and exclude unrelated edits, secrets, personal logs, exports and database dumps. Use synthetic fixtures.

Favor Go standard library and minimal dependencies. Optimize for one-handed mobile use. Protect historical records from configuration changes. Test persistence, imports and sync failures. Keep documentation current and surface tradeoffs before making consequential changes.
