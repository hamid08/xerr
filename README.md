# 📦 xerr — Go Error Handling Framework

A lightweight, production-ready error handling package for Go with:

- Domain-driven error types
- HTTP & gRPC mapping
- Stack trace support
- Metadata support
- Clean API for services and handlers

## 🚀 Features

- Typed errors (Validation, NotFound, etc.)
- `errors.Is` / `errors.As` support
- Stack trace capture
- Metadata for debugging & observability
- HTTP response mapper
- gRPC status mapper
- Clean helper API (no boilerplate)

## 📥 Installation

```bash
go get github.com/hamid08/xerr
🧠 Core Concept
xerr separates domain error, transport layer, and infrastructure concerns.

Service Layer → xerr (domain errors)
HTTP Layer → httpx (response mapping)
gRPC Layer → grpcx (status mapping)

🧱 Error Types
Goconst (
    Validation   ErrorType = "VALIDATION"
    Unauthorized ErrorType = "UNAUTHORIZED"
    Forbidden    ErrorType = "FORBIDDEN"
    NotFound     ErrorType = "NOT_FOUND"
    Conflict     ErrorType = "CONFLICT"
    Internal     ErrorType = "INTERNAL"
)
✍️ Basic Usage
Validation Error
Goreturn xerr.ValidationError("email is required")
Not Found Error
Goreturn xerr.NotFoundError("user not found")
Conflict Error
Goreturn xerr.ConflictError("user already exists")
Internal Error (wrap real error)
Goreturn xerr.InternalError(err)
🔁 Wrapping Errors
Gouser, err := repo.FindByID(id)
if err != nil {
    return xerr.WrapNotFound(err, "user not found")
}
🧠 Adding Metadata
Metadata is useful for logging, tracing, and debugging.
Goreturn xerr.ValidationError("invalid input").
    WithMeta("field", "email").
    WithMeta("value", "test@gmail.com")
🌐 HTTP Integration
Response Format
JSON{
  "success": false,
  "error": {
    "type": "VALIDATION",
    "message": "email is required",
    "meta": {
      "field": "email"
    }
  }
}
Handler Usage
Gofunc handler(w http.ResponseWriter, r *http.Request) {
    email := r.URL.Query().Get("email")
    if email == "" {
        httpx.Fail(w, xerr.ValidationError("email is required"))
        return
    }
    httpx.OK(w, map[string]string{
        "email": email,
    })
}
Service Layer Example
Gofunc (s *UserService) GetUser(id string) (User, error) {
    user, err := s.repo.FindByID(id)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return User{}, xerr.NotFoundError("user not found")
        }
        return User{}, xerr.InternalError(err)
    }
    return user, nil
}
⚡ HTTP Writer Helpers

httpx.OK(w, data)
httpx.Fail(w, err)

📡 gRPC Integration
Automatically maps domain errors to gRPC status codes.
Example
Gofunc (s *UserService) GetUser(ctx context.Context, req *pb.Request) (*pb.User, error) {
    user, err := s.repo.Find(req.Id)
    if err != nil {
        return nil, xerr.WrapNotFound(err, "user not found")
    }
    return &pb.User{
        Id: user.ID,
    }, nil
}
gRPC Error Mapping

































xerr TypegRPC CodeValidationInvalidArgumentUnauthorizedUnauthenticatedForbiddenPermissionDeniedNotFoundNotFoundConflictAlreadyExistsInternalInternal
🧩 Architecture Rules
✔ DO

Use xerr only in service layer
Wrap infrastructure errors
Return typed domain errors

❌ DON'T

Don’t return raw errors.New() from service layer
Don’t mix HTTP logic inside services
Don’t leak SQL errors to handler

🧪 Example Flow
textHandler → Service → Repository
     ↓        ↓         ↓
   httpx     xerr     raw error
🧠 Best Practices

Prefer typed errors: xerr.NotFoundError("user not found")
Wrap external errors: xerr.WrapNotFound(err, "user not found")
Add metadata for debugging: .WithMeta("user_id", id)

🚀 Why xerr?
Without xerr:
Goreturn errors.New("user not found")
With xerr:
Goreturn xerr.NotFoundError("user not found")
Benefits:

Clear
Typed
Mappable
Observable
Production ready

📌 Future Improvements

Stack trace rendering in logs
OpenTelemetry integration
JSON structured logger (zap hook)
Error grouping per module
Panic recovery middleware

🏁 Summary
xerr helps you build clean, structured, and observable error handling across Go services (HTTP + gRPC).