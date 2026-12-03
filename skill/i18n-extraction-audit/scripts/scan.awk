# Lite i18n scanner, rules R01-R05. Heuristic, line based.
# Prints file:line: RULE message and exits 1 when something was found.

function report(rule, msg) {
  print FILENAME ":" FNR ": " rule " " msg
  found = 1
}

{
  line = $0
  if (line ~ /i18n-ignore/) next
  if (line ~ /^[ \t]*(\/\/|\/\*|\*|#|<!--)/) next

  # R01 visible text in markup or UI calls
  if (line ~ /<[A-Za-z][^<>]*>[^<>{}$]*[A-Za-z][A-Za-z][^<>{}$]*<\// && line !~ /<(code|pre|kbd|script|style)[ >]/) {
    report("R01", "visible text is embedded in markup; extract it to a translation key")
  } else if (line ~ /(placeholder|title|alt|aria-label|label)="[^"{}]*[A-Za-z][A-Za-z][^"{}]*"/) {
    report("R01", "visible text is embedded in an attribute; extract it to a translation key")
  } else if (line ~ /(alert|setTitle|setText|setLabel|showToast|Text|Label)\([ ]*["'][^"']*[A-Za-z][A-Za-z]/) {
    report("R01", "visible text is embedded in a UI call; extract it to a translation key")
  }

  # R02 concatenation of translatable text
  if (line ~ /(^|[^A-Za-z_])(t|translate|gettext)\([ ]*["'][^"']*["'][^()]*\)[ ]*\+/ || line ~ /\$t\([^()]*\)[ ]*\+/ || line ~ /\+[ ]*(\$t|t|translate|gettext)\([ ]*["']/ || line ~ /getString\([^)]*\)[ ]*\+/) {
    report("R02", "translatable text is concatenated; use one message with placeholders")
  }

  # R03 manual plural
  if (line ~ /(==|!=|>)=?[ ]*1[ ]*\?[^:]*["'`]/ || line ~ /if[ ]*\([ ]*[A-Za-z_.]+[ ]*==[ ]*1[ ]*\)[ ]*["']/) {
    report("R03", "plural is chosen by hand; use ICU plural rules")
  }

  # R04 fixed date format or no locale
  if (line ~ /toLocale(Date|Time)?String\([ ]*(undefined[ ]*)?[,)]/ || line ~ /Intl\.DateTimeFormat\([ ]*\)/ || line ~ /(SimpleDateFormat|DateFormat|ofPattern|format|strftime)\([ ]*["'][^"']*(yyyy|YYYY|MM\/|\/MM|dd\/|\/dd|DD\/|\/DD|%Y|%m|%d)/) {
    report("R04", "date uses a fixed format or no locale; pass a locale or use Intl")
  }

  # R05 fixed currency symbol or number separator
  if (line ~ /(€|£|¥)[ ]*[0-9{$]/ || line ~ /[0-9}][ ]*(€|£|¥)/ || line ~ /["'`][ ]*(€|£|¥)[ ]*["'`]/ || line ~ /["'`][^"'`]*\$[ ]?[0-9]/ || line ~ /["']\$["'][ ]*\+/ || line ~ /\+[ ]*["']\$["']/ || line ~ /toFixed\([0-9]*\)\.replace\(/ || line ~ /\.replace\([ ]*["'][.,]["'][ ]*,[ ]*["'][.,]["']/) {
    report("R05", "currency symbol or number separator is fixed; use locale-aware number formatting")
  }
}

END {
  if (found) exit 1
  exit 0
}
