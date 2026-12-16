package app

// Kind classifies an application error so inbound adapters can map it to a
// transport-specific response.
type Kind int

const (
	KindInvalid Kind = iota
	KindNotFound
	KindForbidden
	KindConflict
	KindTooMany
	KindCapacity
	KindInternal
)

// Error is a typed application error carrying a user-facing message and an
// optional underlying cause for server-side logging.
type Error struct {
	Kind  Kind
	Msg   string
	Cause error
}

func (e *Error) Error() string { return e.Msg }

func (e *Error) Unwrap() error { return e.Cause }

func invalid(msg string) *Error   { return &Error{Kind: KindInvalid, Msg: msg} }
func notFound(msg string) *Error  { return &Error{Kind: KindNotFound, Msg: msg} }
func forbidden(msg string) *Error { return &Error{Kind: KindForbidden, Msg: msg} }
func conflict(msg string) *Error  { return &Error{Kind: KindConflict, Msg: msg} }
func tooMany(msg string) *Error   { return &Error{Kind: KindTooMany, Msg: msg} }
func capacity(msg string) *Error  { return &Error{Kind: KindCapacity, Msg: msg} }
func internalErr(msg string, cause error) *Error {
	return &Error{Kind: KindInternal, Msg: msg, Cause: cause}
}
