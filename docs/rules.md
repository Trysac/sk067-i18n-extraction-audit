# Rules

Every rule is a heuristic on single lines. Review each finding; use `i18n-ignore` on a
line that is a false positive.

## R01

**What:** visible text embedded in markup (`<button>Save</button>`), in the attributes
`placeholder`, `title`, `alt`, `aria-label`, `label`, or in UI calls such as `alert("...")`,
`Text("...")`, `toast.success("...")`.
**Why:** a translator cannot reach text that is not in a catalog.
**Fix:** move the text to a key and render it with the translation function.
**Caveat:** technical tokens (`snake_case`, paths, entities, `<code>` content) are ignored;
multi-line markup text is not seen.

## R02

**What:** a translated text joined with `+` (`t("hello") + name`, `getString(...) + x`).
**Why:** word order differs between languages.
**Fix:** one message with a placeholder: `t("hello", { name })`.
**Caveat:** only `t`, `$t`, `translate`, `gettext` and `getString` calls are recognised.

## R03

**What:** a hand-written plural (`n === 1 ? "item" : "items"`, `if (count == 1) "item" else ...`).
**Why:** many languages have more than two plural forms.
**Fix:** an ICU message: `{count, plural, one {# item} other {# items}}`.
**Caveat:** a ternary on `1` whose branch holds a string is flagged even if it is not a plural.

## R04

**What:** `toLocaleDateString()` without locale, `Intl.DateTimeFormat()` without locale, or a
fixed pattern such as `format("dd/MM/yyyy")`, `SimpleDateFormat("MM/dd/yyyy")`.
**Why:** date order and names depend on the locale.
**Fix:** pass the user locale or use `Intl.DateTimeFormat(locale, options)`.
**Caveat:** a pattern is detected only when it contains a date part with a separator or `yyyy`.

## R05

**What:** a fixed currency symbol or number separator (`"Total: $5.00"`, `"€" + price`,
`toFixed(2).replace(".", ",")`).
**Why:** symbol position, separators and currency depend on the locale.
**Fix:** `Intl.NumberFormat(locale, { style: "currency", currency })`.
**Caveat:** a `$` followed by a digit inside any string is flagged.

## R06

**What:** a key present in the base language and absent or empty in another language.
**Why:** users of that language see the fallback or a raw key.
**Fix:** send the key to translation. Keys are flattened with dots, array items use their index.

## R07

**What:** placeholder names differ between the base and another language for the same key
(`{name}` against `{nombre}`). `{name}`, `{{name}}` and ICU arguments are recognised.
**Why:** a renamed placeholder is never filled and appears literally.
**Fix:** keep the placeholder names of the base language.
**Caveat:** text inside ICU branches is not scanned for names.

## R08

**What:** a base key whose string never appears as a literal in the code given to `--src`.
**Why:** orphan keys are translated for nothing.
**Fix:** delete the key or the dead code path.
**Caveat:** keys built at run time are matched by literal prefix (`"errors." + code`) only.
