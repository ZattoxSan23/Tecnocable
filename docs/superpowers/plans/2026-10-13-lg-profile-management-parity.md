# LG Profile Management Parity Implementation Plan

> **For agentic workers:** Implement directly in this session; delegation is disabled by current instructions.

**Goal:** LG webOS asks for account credentials before showing profile administration, then presents the Android TV profile list and editor interactions with matching visual hierarchy and secure PIN flows.

**Architecture:** Keep the temporary management grant in component memory for the current administration visit. Send it on profile and entry PIN mutations; revoke it when leaving. Preserve profile data through the existing `onProfilesChanged` callback.

**Tech Stack:** React, TypeScript, CSS, Vitest, existing Go API.

## Global Constraints

- Preserve all existing user changes in the dirty workspace.
- Keep DNI, account password, and PIN out of persisted storage.
- Use existing API endpoints and LG remote focus conventions.

---

### Task 1: Gate the administration screen

**Files:** `webos/src/features/profiles/ProfileManagementScreen.tsx`, `webos/src/features/profiles/ProfileManagementScreen.test.tsx`

- Add a test that the first screen asks for DNI and account password and hides profile cards until the grant request succeeds.
- Run `npm test -- src/features/profiles/ProfileManagementScreen.test.tsx` from `webos` and confirm failure.
- Implement the initial reauthentication gate, clear the password after each attempt, map invalid credentials/service errors, and revoke the temporary grant on exit.
- Run the same test until it passes.

### Task 2: Align list, editor, and PIN interactions

**Files:** `webos/src/features/profiles/ProfileManagementScreen.tsx`, `webos/src/features/profiles/profileManagement.css`, `webos/src/features/profiles/ProfileManagementScreen.test.tsx`

- Add tests for editing after authentication, grant reuse for consecutive mutations, expiry reauthentication, and entry PIN confirmation/recovery.
- Implement Android style horizontal profile cards, type and avatar choices, editor PIN controls, and four digit confirmation. Keep server templates available.
- Run the focused tests and `npm run typecheck` from `webos`.

### Task 3: Verify and package

**Files:** `webos/src/features/profiles/ProfileManagementScreen.test.tsx`

- Run full `npm test` and `npm run build` from `webos`.
- Package the webOS app with the existing local CLI and inspect the resulting artifact.
