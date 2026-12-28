package runtime

import "strconv"

func parseBool(s string) (bool, error) {
	b, err := strconv.ParseBool(s)
	if err != nil {
		switch s {
		case "y", "Y", "yes", "YES", "Yes", "on", "ON", "On":
			return true, nil
		case "n", "N", "no", "NO", "No", "off", "OFF", "Off":
			return false, nil
		}
		return false, strconv.ErrSyntax
	}
	return b, nil
}
