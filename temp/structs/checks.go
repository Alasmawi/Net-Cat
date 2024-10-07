package netcat

import "regexp"

func asciiChck(strToCheck string) bool {
	eng := regexp.MustCompile(`^[ -~]*$`)

	return eng.MatchString(strToCheck)
}
