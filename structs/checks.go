package netcat

import "regexp"

func asciiChck(strToCheck string) bool {
	eng := regexp.MustCompile(`[a-zA-Z0-9]`)

	return eng.MatchString(strToCheck)
}
