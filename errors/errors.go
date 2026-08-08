package errors

type Error string

func (e Error) Error() string {
	return string(e)
}

const (
	INVALID_FLAG_ERROR = Error("INVALID FLAG.\n\tdpbib -h to show help")
	INPUT_ERROR        = Error("INPUT ERROR.\n\tdpbib -h to show help")
)
