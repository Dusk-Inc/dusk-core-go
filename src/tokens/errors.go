package tokens

const (
	ErrorCategoryInput      = "input"
	ErrorCategoryAuth       = "auth"
	ErrorCategoryAccess     = "access"
	ErrorCategoryConflict   = "conflict"
	ErrorCategoryNotFound   = "not_found"
	ErrorCategoryRateLimit  = "rate_limit"
	ErrorCategoryDependency = "dependency"
	ErrorCategoryStorage    = "storage"
	ErrorCategoryInternal   = "internal"
)

const (
	ErrorCodeInvalidInput        = "INVALID_INPUT"
	ErrorCodeUnauthorized        = "UNAUTHORIZED"
	ErrorCodeForbidden           = "FORBIDDEN"
	ErrorCodeNotFound            = "NOT_FOUND"
	ErrorCodeConflict            = "CONFLICT"
	ErrorCodeRateLimited         = "RATE_LIMITED"
	ErrorCodeRecoveryLocked      = "RECOVERY_LOCKED"
	ErrorCodeDatabaseError       = "DATABASE_ERROR"
	ErrorCodeStorageError        = "STORAGE_ERROR"
	ErrorCodeServerError         = "SERVER_ERROR"
	ErrorCodeNetworkError        = "NETWORK_ERROR"
	ErrorCodeDependencyFailure   = "DEPENDENCY_FAILURE"
	ErrorCodeDatabaseUnavailable = "DB_UNAVAILABLE"
	ErrorCodeTimeout             = "TIMEOUT"
	ErrorCodeInternalError       = "INTERNAL_ERROR"
	ErrorCodeNotImplemented      = "NOT_IMPLEMENTED"
)

var ErrorMessageByCode = map[string]string{
	ErrorCodeInvalidInput:        "Input validation failed.",
	ErrorCodeUnauthorized:        "Authentication is required.",
	ErrorCodeForbidden:           "Access is not allowed.",
	ErrorCodeNotFound:            "The requested resource was not found.",
	ErrorCodeConflict:            "The request conflicts with current state.",
	ErrorCodeRateLimited:         "Too many requests were received.",
	ErrorCodeRecoveryLocked:      "Recovery has been locked.",
	ErrorCodeDatabaseError:       "A database error occurred.",
	ErrorCodeStorageError:        "A storage error occurred.",
	ErrorCodeServerError:         "A server error occurred.",
	ErrorCodeNetworkError:        "A network error occurred.",
	ErrorCodeDependencyFailure:   "A required dependency failed.",
	ErrorCodeDatabaseUnavailable: "The database is unavailable.",
	ErrorCodeTimeout:             "The operation timed out.",
	ErrorCodeInternalError:       "An internal error occurred.",
	ErrorCodeNotImplemented:      "The operation is not implemented.",
}

var ErrorCategoryByCode = map[string]string{
	ErrorCodeInvalidInput:        ErrorCategoryInput,
	ErrorCodeUnauthorized:        ErrorCategoryAuth,
	ErrorCodeForbidden:           ErrorCategoryAccess,
	ErrorCodeNotFound:            ErrorCategoryNotFound,
	ErrorCodeConflict:            ErrorCategoryConflict,
	ErrorCodeRateLimited:         ErrorCategoryRateLimit,
	ErrorCodeRecoveryLocked:      ErrorCategoryRateLimit,
	ErrorCodeDatabaseError:       ErrorCategoryStorage,
	ErrorCodeStorageError:        ErrorCategoryStorage,
	ErrorCodeServerError:         ErrorCategoryInternal,
	ErrorCodeNetworkError:        ErrorCategoryDependency,
	ErrorCodeDependencyFailure:   ErrorCategoryDependency,
	ErrorCodeDatabaseUnavailable: ErrorCategoryStorage,
	ErrorCodeTimeout:             ErrorCategoryDependency,
	ErrorCodeInternalError:       ErrorCategoryInternal,
	ErrorCodeNotImplemented:      ErrorCategoryInternal,
}

var ErrorRetryableByCode = map[string]bool{
	ErrorCodeInvalidInput:        false,
	ErrorCodeUnauthorized:        false,
	ErrorCodeForbidden:           false,
	ErrorCodeNotFound:            false,
	ErrorCodeConflict:            false,
	ErrorCodeRateLimited:         true,
	ErrorCodeRecoveryLocked:      true,
	ErrorCodeDatabaseError:       true,
	ErrorCodeStorageError:        true,
	ErrorCodeServerError:         false,
	ErrorCodeNetworkError:        true,
	ErrorCodeDependencyFailure:   true,
	ErrorCodeDatabaseUnavailable: true,
	ErrorCodeTimeout:             true,
	ErrorCodeInternalError:       false,
	ErrorCodeNotImplemented:      false,
}
