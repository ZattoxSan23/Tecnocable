# LG Horizontal Focus Cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make focused LG movie and series cards change from portrait to a 16:9 landscape presentation, matching the Android TV rail behavior.

**Architecture:** Keep each card as one focusable button so D-pad navigation and selection remain unchanged. Give VOD cards a fixed-height portrait resting state and a wider focused state that occupies real horizontal space in home rails; swap poster artwork for backdrop/artwork with CSS focus selectors and reveal metadata over a gradient. Keep Top 10 as its separate Android-style ranked portrait treatment, and preserve the existing focus marker fallback for the simulator.

**Tech Stack:** React 19, TypeScript, CSS, Vitest/jsdom, webOS 26 Simulator.

## Global Constraints

- Preserve the dark Tecnocable palette and cyan focus ring.
- Do not change playback, API calls, or navigation semantics.
- The focused state must also work through `data-tv-focused="true"` when the simulator window lacks system focus.
- Honor `prefers-reduced-motion`.

---

### Task 1: Home movie and series cards

**Files:**
- Modify: `webos/src/features/home/HomeRails.tsx`
- Modify: `webos/src/features/home/home.css`
- Create: `webos/src/features/home/VideoCardArtwork.tsx`
- Test: `webos/src/features/home/HomeRails.test.tsx`

**Interfaces:**
- Consumes: `HomeItem`, `videoCardFocus`, `poster_url`, `backdrop_url`, `artwork_url`, `thumbnail_url`.
- Produces: focused `.vod-card` with `.portrait-art`, `.landscape-art`, `.focus-overlay`, and a 16:9 width; ranked cards stay `.poster-card`.

- [x] **Step 1: Write the failing test** for a movie with a poster and backdrop: render `HomeRails`, focus its button, assert the alternate landscape image exists, the overlay contains the title and rating, and the button's computed width changes from portrait to landscape. Assert the Top 10 card remains portrait.
- [x] **Step 2: Run** `npm test -- --run src/features/home/HomeRails.test.tsx` inside `webos`; it failed because no landscape art or width rule existed.
- [x] **Step 3: Implement** a VOD-only card class and two artwork layers. Use CSS width `167px` at rest and `444px` on focus with a fixed `250px` card height, and display the landscape artwork plus gradient overlay only while focused. Leave channel and ranked cards unchanged.
- [x] **Step 4: Run** the targeted test and confirm green.

### Task 2: Browse parity and verification

**Files:**
- Modify: `webos/src/app/App.tsx`
- Modify: `webos/src/styles.css`
- Modify: `webos/src/focus/cardFocus.test.ts`
- Modify: `docs/verification/lg-webos/progress.md`

**Interfaces:**
- Consumes: the VOD card styling and the existing `focusTvTarget`/`videoCardFocus` behavior.
- Produces: browse movie/series cards with the same landscape focus presentation without changing their click targets.

- [x] **Step 1: Write the failing test** for CSS focus and `data-tv-focused` behavior on `.vod-card`, including portrait width restoration on blur; reduced-motion transition suppression is specified in CSS.
- [x] **Step 2: Run** `npm test -- --run src/focus/cardFocus.test.ts`; it failed because `.vod-card` had no horizontal state.
- [x] **Step 3: Add** VOD card markup in browse results and shared focus CSS; retain a cyan ring and dark overlay. Keep Top 10 scale and search-result styling as before.
- [x] **Step 4: Run** `npm test`, `npm run package:webos`, and inspect a focused VOD card through the running simulator's computed dimensions and artwork visibility. Record the result and package hash in the verification log.
