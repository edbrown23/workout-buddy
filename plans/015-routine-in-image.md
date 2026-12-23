# 015 · Ship the routine in the image

**Status** Complete

**Dependencies** 003, 010

## Objective

Make routine.yaml in this repository the only copy. Pushing a routine change to main deploys it, with no second commit in the home lab repository.

## Requirements and design decisions

- Copy routine.yaml into the image at /config/routine.yaml, where ROUTINE_PATH already points. No application code changes.
- A mount over /config still overrides the built-in file, so the Compose install works unchanged.
- Remove the ConfigMap, volume, mount and duplicate file from the home lab repository.
- The live routine is then always the one CI tested with that version of the code.

Tradeoffs:

- A routine change needs a CI build and a Flux image update instead of only a ConfigMap update.
- Rolling back the image also rolls back the routine.
- The routine becomes part of the published image. It is already public in this repository.

## Implementation checklist

- [x] Allow routine.yaml in .dockerignore and copy it in the Dockerfile, readable by the non-root user
- [x] Update README.md and DEPLOYMENT.md, which describe the mounted file and the home lab copy
- [x] After acceptance, push and confirm the cluster runs the new image
- [x] Confirm both routine copies still match, then remove the home lab copy, ConfigMap, volume and mount
- [x] Confirm the app restarts without the mount and shows the current routine

## Acceptance criteria and edge cases

- The image starts without a /config mount and serves the repository's routine.
- With a different file mounted at /config, the app uses the mounted file.
- An empty /config mount still fails at startup with a routine load error rather than using the built-in file.
- The home lab mount is removed only after the new image is live. The previous image cannot start without it.
- After the mount is removed, rolling back to an image older than this change requires restoring it.

## Testing strategy

Build the image, then run it with and without a mounted routine against a disposable database. Check that no other new files enter the image. Render the home lab manifests before pushing them, then check the rollout and the live schedule.

## Out of scope

Changes to exercises, reloading without a restart, fetching the routine from GitHub at runtime and an in-app routine editor.

## Verification — December 23, 2026

- Built the image and ran it with a read-only filesystem against disposable PostgreSQL. Without a mount it served the repository's routine. With a different routine mounted at /config it served that one. With an empty /config mount it exited with a routine load error.
- The routine in the image is identical to routine.yaml. The image's app, config and import directories contain only the binary and the routine.
- Go vet and tests passed, including the integration tests against disposable PostgreSQL.
- Rendered the home lab cleanup in a scratch copy: only the ConfigMap, volume and mount are removed.
- The image was built locally for arm64. CI built the amd64 image for the cluster.
- The published image rolled out with its routine identical to the mounted copy. After Eric approved it, the home lab ConfigMap, volume, mount and duplicate file were removed. The app restarted without the mount, passed its health check and served the repository's routine.
