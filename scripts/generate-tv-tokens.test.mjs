import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const tokens = JSON.parse(readFileSync(new URL('../design/tv/tokens.json', import.meta.url), 'utf8'));
const css = readFileSync(new URL('../packages/tv-client/src/theme/tokens.css', import.meta.url), 'utf8');
const kotlin = readFileSync(new URL('../app/src/main/java/com/tecnocable/go/presentation/theme/TvDesignTokens.kt', import.meta.url), 'utf8');
const theme = readFileSync(new URL('../app/src/main/java/com/tecnocable/go/presentation/theme/Theme.kt', import.meta.url), 'utf8');
const styles = readFileSync(new URL('../packages/tv-client/src/styles.css', import.meta.url), 'utf8');
const accountStyles = readFileSync(new URL('../packages/tv-client/src/features/account/account.css', import.meta.url), 'utf8');

test('shares focus, geometry and motion tokens between CSS and Compose', () => {
  assert.equal(tokens.spacing.sm, 16);
  assert.equal(tokens.radius.card, 8);
  assert.equal(tokens.motion.focusMs, 150);
  assert.equal(tokens.type.hero, 52);
  assert.match(css, /--tv-spacing-sm: 16px;/);
  assert.match(css, /--tv-radius-card: 8px;/);
  assert.match(css, /--tv-motion-focus-ms: 150ms;/);
  assert.match(css, /--tv-type-hero: 52px;/);
  assert.match(kotlin, /val SpacingSm = 16.dp/);
  assert.match(kotlin, /val RadiusCard = 8.dp/);
  assert.match(kotlin, /const val MotionFocusMs = 150/);
  assert.match(kotlin, /val TypeHero = 52.sp/);
});

test('detail and Account headings use the same design scale on web and Compose', () => {
  assert.equal(tokens.type.detail, 40);
  assert.match(css, /--tv-type-detail: 40px;/);
  assert.match(kotlin, /val TypeDetail = 40.sp/);
  assert.match(theme, /headlineLarge = TextStyle\([^\n]+fontSize = TvDesignTokens.TypeDetail/);
  assert.match(styles, /\.detail h1\{font-size:var\(--tv-type-detail\)/);
  assert.match(accountStyles, /\.account-screen h1\{font-size:var\(--tv-type-hero\)/);
});
