# i18n readiness checklist (R01-R05)

## R01 embedded text
- [ ] No literal words between tags: `<button>Save</button>` becomes `<button>{t("save")}</button>`.
- [ ] `placeholder`, `title`, `alt`, `aria-label` use keys.
- [ ] Dialog, toast and widget calls (`alert`, `Text`, `toast`) use keys.
- [ ] Technical strings (ids, paths, log messages) stay as they are.

## R02 concatenation
- [ ] One message per sentence: `t("hello", { name })`, never `t("hello") + name`.
- [ ] Word order and grammar belong to the translator.

## R03 plurals
- [ ] No `count === 1 ?` choosing a word.
- [ ] ICU: `{count, plural, one {# item} other {# items}}`.

## R04 dates
- [ ] `toLocaleDateString(locale, options)` or `Intl.DateTimeFormat(locale, options)`.
- [ ] No hand-written patterns such as `dd/MM/yyyy`.

## R05 currency and numbers
- [ ] `Intl.NumberFormat(locale, { style: "currency", currency })`.
- [ ] No `"$" + price`, no `toFixed(2).replace(".", ",")`.

## Before sending to translators
- [ ] Every finding is fixed or marked `i18n-ignore` with a reason.
- [ ] Keys are stable, lower-case and grouped by component.
