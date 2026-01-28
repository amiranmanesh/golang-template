package customerrors

import "net/http"

var (
	// ---------- System & Server ----------

	InternalError = CustomError{
		code: "InternalError",
		messageDictionary: map[string]string{
			"fa-ir": "خطای داخلی سرور رخ داده است",
			"en":    "Internal server error",
		},
		httpStatus: http.StatusInternalServerError,
	}

	ServiceUnavailable = CustomError{
		code: "ServiceUnavailable",
		messageDictionary: map[string]string{
			"fa-ir": "سرویس در حال حاضر در دسترس نمی‌باشد",
			"en":    "Service temporarily unavailable",
		},
		httpStatus: http.StatusServiceUnavailable,
	}

	Timeout = CustomError{
		code: "Timeout",
		messageDictionary: map[string]string{
			"fa-ir": "درخواست شما به دلیل طولانی شدن زمان پاسخ‌دهی لغو شد",
			"en":    "Request timed out",
		},
		httpStatus: http.StatusGatewayTimeout,
	}

	// ---------- Authorization & Access ----------

	Unauthorized = CustomError{
		code: "Unauthorized",
		messageDictionary: map[string]string{
			"fa-ir": "احراز هویت انجام نشده یا نامعتبر است",
			"en":    "Unauthorized or invalid authentication",
		},
		httpStatus: http.StatusUnauthorized,
	}

	Forbidden = CustomError{
		code: "Forbidden",
		messageDictionary: map[string]string{
			"fa-ir": "شما اجازه‌ی انجام این عملیات را ندارید",
			"en":    "You are not allowed to perform this operation",
		},
		httpStatus: http.StatusForbidden,
	}

	AccessDenied = CustomError{
		code: "AccessDenied",
		messageDictionary: map[string]string{
			"fa-ir": "دسترسی به منبع مورد نظر مجاز نیست",
			"en":    "Access denied to the requested resource",
		},
		httpStatus: http.StatusForbidden,
	}

	// ---------- Input & Validation ----------

	BadRequest = CustomError{
		code: "BadRequest",
		messageDictionary: map[string]string{
			"fa-ir": "درخواست ارسالی نامعتبر است",
			"en":    "Bad request",
		},
		httpStatus: http.StatusBadRequest,
	}

	InvalidArgument = CustomError{
		code: "InvalidArgument",
		messageDictionary: map[string]string{
			"fa-ir": "داده‌های ورودی معتبر نیستند",
			"en":    "Invalid argument or input data",
		},
		httpStatus: http.StatusBadRequest,
	}

	InvalidStatus = CustomError{
		code: "InvalidStatus",
		messageDictionary: map[string]string{
			"fa-ir": "وضعیت ارائه شده نامعتبر است",
			"en":    "The provided status is invalid",
		},
		httpStatus: http.StatusBadRequest,
	}

	// ---------- Resource Errors ----------

	NotFound = CustomError{
		code: "NotFound",
		messageDictionary: map[string]string{
			"fa-ir": "منبع مورد نظر یافت نشد",
			"en":    "Resource not found",
		},
		httpStatus: http.StatusNotFound,
	}

	AlreadyExists = CustomError{
		code: "AlreadyExists",
		messageDictionary: map[string]string{
			"fa-ir": "منبع قبلا ایجاد شده است",
			"en":    "Resource already exists",
		},
		httpStatus: http.StatusConflict,
	}

	TooManyRequests = CustomError{
		code: "TooManyRequests",
		messageDictionary: map[string]string{
			"fa-ir": "تعداد درخواست‌های شما از حد مجاز بیشتر است",
			"en":    "Too many requests",
		},
		httpStatus: http.StatusTooManyRequests,
	}

	// ---------- HTTP ----------

	HTTPStatusUnauthorized = CustomError{
		code: "HTTPStatusUnauthorized",
		messageDictionary: map[string]string{
			"fa-ir": "دسترسی غیرمجاز",
			"en-us": "unauthorized access",
		},
		httpStatus: http.StatusBadRequest,
	}
	HTTPStatusForbidden = CustomError{
		code:       "HTTPStatusForbidden",
		httpStatus: http.StatusBadRequest,
		messageDictionary: map[string]string{
			"fa-ir": "دسترسی به این منبع ممنوع است",
			"en-us": "access to this resource is forbidden",
		},
	}
	HTTPStatusNotOK = CustomError{
		code: "HTTPStatusNotOK",
		messageDictionary: map[string]string{
			"fa-ir": "وضعیت HTTP OK نیست",
			"en-us": "HTTP status is not OK",
		},
		httpStatus: http.StatusBadRequest,
	}

	// ---------- Generic ----------

	Unknown = CustomError{
		code: "Unknown",
		messageDictionary: map[string]string{
			"fa-ir": "خطای ناشناخته‌ای رخ داده است",
			"en":    "An unknown error occurred",
		},
		httpStatus: http.StatusInternalServerError,
	}

	// ---------- Policy ----------

	MockDepositNotEnabled = CustomError{
		code: "MockDepositNotEnabled",
		messageDictionary: map[string]string{
			"fa-ir": "قابلیت شبیه‌سازی واریز غیرفعال است",
			"en":    "Mock deposit feature is not enabled",
		},
		httpStatus: http.StatusForbidden,
	}
)
