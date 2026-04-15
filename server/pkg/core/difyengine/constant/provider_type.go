package constant

type ProviderType int

const (
	UNKNOWN ProviderType = iota
	OpenaiApiCompatible
	Custom
)

func FromProviderString(v string) ProviderType {
	switch v {
	case "langgenius/openai_api_compatible/openai_api_compatible":
		return OpenaiApiCompatible
	case "custom": // Custom provider type
		return Custom
	default:
		return UNKNOWN
	}
}
