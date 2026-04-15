package constant

type FileCompareItem int

const (
	Type FileCompareItem = iota
	Size
	Name
	Url
	Extension
	MimeType
	TransferMethod
)

func (m FileCompareItem) String() string {
	switch m {
	case Type:
		return "type"
	case Size:
		return "size"
	case Name:
		return "name"
	case Url:
		return "url"
	case Extension:
		return "extension"
	case MimeType:
		return "mime_type"
	case TransferMethod:
		return "transfer_method"
	}
	return ""
}
