package services

// TCGeneratorFunc adapts a configured consent-string encoder.
type TCGeneratorFunc func(purposes []string, vendors []string) string

var tcGenerator TCGeneratorFunc

// SetTCGenerator registers a deployment's encoder before the API starts.
func SetTCGenerator(generator TCGeneratorFunc) {
	tcGenerator = generator
}

func GenerateTCString(purposes []string, vendors []string) string {
	if tcGenerator == nil {
		return ""
	}
	return tcGenerator(purposes, vendors)
}
