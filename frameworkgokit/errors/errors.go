package errors

import (
    "fmt"
)

type Kind string

const (
    NotFound     Kind = "not_found"
    Validation   Kind = "validation"
    Conflict     Kind = "conflict"
    Unauthorized Kind = "unauthorized"
    Forbidden    Kind = "forbidden"
    RateLimited  Kind = "rate_limited"
    Unavailable  Kind = "unavailable"
    Internal     Kind = "internal"
)

type Error struct {
    kind    Kind
    code    string
    message string
    cause   error
    details []FieldError
}

type FieldError struct {
    Field   string `json:"field"`
    Rule    string `json:"rule"`
    Message string `json:"message"`
}

func New(kind Kind, code, message string) *Error {
    return &Error{kind: kind, code: code, message: message}
}

func (e *Error) Error() string {
    if e.cause != nil {
        return fmt.Sprintf("%s: %s: %v", e.code, e.message, e.cause)
    }
    return fmt.Sprintf("%s: %s", e.code, e.message)
}

func (e *Error) Kind() Kind {
    return e.kind
}

func (e *Error) Code() string {
    return e.code
}

func (e *Error) Message() string {
    return e.message
}

func (e *Error) WithCause(err error) *Error {
    e.cause = err
    return e
}

func (e *Error) WithDetails(details []FieldError) *Error {
    e.details = details
    return e
}

// HTTPStatus returns the appropriate HTTP status code for a error kind
func HTTPStatus(kind Kind) int {
    switch kind {
    case NotFound:
        return 404
    case Validation:
        return 400
    case Conflict:
        return 409
    case Unauthorized:
        return 401
    case Forbidden:
        return 403
    case RateLimited:
        return 429
    case Unavailable:
        return 503
    default:
        return 500
    }
}
