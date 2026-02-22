package tokens

import "regexp"

var (
	RegexHex64                 = regexp.MustCompile(`^[a-f0-9]{64}$`)
	RegexBase6416Byte          = regexp.MustCompile(`^[A-Za-z0-9+/]{22}==$`)
	RegexPIN6Digits            = regexp.MustCompile(`^\d{6}$`)
	RegexHex                   = regexp.MustCompile(`^[0-9a-f]+$`)
	RegexHexEvenLength         = RegexHex
	RegexUnicodeMarksGlobal    = regexp.MustCompile(`\p{M}+`)
	RegexWhitespaceRunsGlobal  = regexp.MustCompile(`\s+`)
	RegexNonAlphanumericGlobal = regexp.MustCompile(`[^a-z0-9 ]+`)
	RegexTrailingSlashGlobal   = regexp.MustCompile(`/+$`)
	RegexHyphenGlobal          = regexp.MustCompile(`-`)
)
