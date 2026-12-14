---
name: verify-arboretum
description: Drive the Arboretum CLI against isolated Git fixtures and record inventory evidence.
---
# Launch
Run npm ci in this directory and install Playwright Chromium. From the repository root run make verify-on. Use one session per checkout.
# Doctor
Run make verify-status to check the sandbox marker and primary path. Use make verify-reset to recreate fixtures.
# Drive
Run make verify-demo. See features/README.md. Never run mutating tests against real projects.
# Evidence
Inspect first.png and inventory.png under .verify/evidence/<branch-slug> and read proof.md. Chromium renders real terminal output with abbreviated home paths.
# Cleanup
Run make verify-off even after failed journeys. Confirm the evidence survives.
# Helpers
control.mjs runs the CLI with isolated HOME and XDG directories. Keep kit/demo-kit.mjs unchanged. Follow the verification plugin's set-up-verification/references/maintenance-checklist.md when updating.

## HTTPS dashboard
Install mkcert and certutil (libnss3-tools). Run make verify-dashboard after verify-on.
The driver creates a private test CA and NSS database under the sandbox, checks
the VERIFY badge and ticket replay rejection, filters Linked rows, and opens
the details panel. Inspect dashboard-first.png and dashboard.webm. Port 18443
must be free. Cleanup removes only the sandbox, never the evidence folder.
