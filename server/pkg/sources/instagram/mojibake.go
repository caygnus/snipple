package instagram

import "unicode/utf8"

func fixMojibake(s string) string {
	b := make([]byte, 0, len(s))

	for _, r := range s {
		if r > 0xFF {
			return s
		}

		b = append(b, byte(r&0xFF))
	}

	if fixed := string(b); fixed != s && utf8.Valid(b) {
		return fixed
	}

	return s
}
