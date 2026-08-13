package errors

type Error string

func (e Error) Error() string {
	return string(e)
}

/* Combining custom error type, with compiler error type*/
func NewError(e Error, err error) Error {
	return Error(e.Error() + "\nStack: " + err.Error())
}

const (
	FORMAT_ERR2        = Error("Invalid Formatting.\n\tStandard APA format: <authors>.(<year>).<title>.<journal>,<volume>(<number>),<pages>.")
	FORMAT_ERR         = Error("Invalid Formatting.")
	INVALID_FLAG_ERROR = Error("INVALID FLAG.\n\tdpbib -h to show help")
	INPUT_ERROR        = Error("INPUT ERROR.\n\tdpbib -h to show help")
	WRITE_FILE_FAILED  = Error("Failed to write file.")
	CREATE_DIR_FAILED  = Error("Failed to create directory")
	CONVERSION_ERROR   = Error("Conversion failed. Check the format.")
)
