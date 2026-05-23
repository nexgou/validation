# Validation Module

Validate Go structs using field tags. Wraps `go-playground/validator/v10` and returns structured per-field errors.

## When to use

Use `ValidationModule` to:

- Validate incoming request bodies (DTOs) before processing
- Enforce business rules on structs (required fields, ranges, formats)
- Register custom validation functions with a named tag

## Configuration

No environment variables required.

## API Reference

### `ValidationService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `ValidateStruct` | `(obj any) error` | Validates all `validate` tags on a struct. Returns `ValidationErrors` on failure |
| `ValidateVar` | `(value any, tag string) error` | Validates a single value against a tag expression |
| `RegisterValidation` | `(tag string, fn validator.Func) error` | Registers a custom validator function |

### `ValidationErrors`

```go
type ValidationErrors []*ValidationError

type ValidationError struct {
    Field   string `json:"field"`
    Tag     string `json:"tag"`
    Message string `json:"message"`
}
```

### `ValidationPipe`

A Nexgou `Pipe` that validates route parameter strings against a tag expression.

### Supported tags (selection)

| Tag | Example | Description |
|-----|---------|-------------|
| `required` | `validate:"required"` | Field must be non-zero |
| `email` | `validate:"email"` | Must be a valid email |
| `min` | `validate:"min=2"` | Min length or value |
| `max` | `validate:"max=100"` | Max length or value |
| `gte` / `lte` | `validate:"gte=18"` | Greater/less than or equal |
| `oneof` | `validate:"oneof=admin user"` | Must be one of the values |
| `uuid` | `validate:"uuid"` | Must be a valid UUID |
| `url` | `validate:"url"` | Must be a valid URL |

## Practical Usage

### 1. Define a DTO with validation tags

```go
type CreateUserDTO struct {
    Name     string `json:"name"  validate:"required,min=2,max=100"`
    Email    string `json:"email" validate:"required,email"`
    Age      int    `json:"age"   validate:"gte=18,lte=120"`
    Role     string `json:"role"  validate:"required,oneof=admin user guest"`
}
```

### 2. Validate in a handler

```go
func (c *UserController) Create(ctx *nexgou.Context) error {
    var dto CreateUserDTO
    if err := ctx.Body(&dto); err != nil {
        return nexgou.BadRequestException("invalid JSON body")
    }
    if err := c.validation.ValidateStruct(dto); err != nil {
        return ctx.JSON(400, nexgou.H{"errors": err})
    }
    user, err := c.users.Create(dto)
    if err != nil {
        return nexgou.InternalServerErrorException(err.Error())
    }
    return ctx.JSON(201, user)
}
```

### 3. Register a custom validator

```go
func NewUserController(v *nexgou.ValidationService) *UserController {
    v.RegisterValidation("strongpass", func(fl validator.FieldLevel) bool {
        pass := fl.Field().String()
        return len(pass) >= 12 && strings.ContainsAny(pass, "0123456789")
    })
    return &UserController{validation: v}
}
```

### 4. Validate a single variable

```go
err := c.validation.ValidateVar(req.Email, "required,email")
```

### 5. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports:     []nexgou.IModule{nexgou.LogModule, nexgou.ValidationModule},
    Controllers: []any{NewUserController},
})
```

---

# Módulo Validation

Validación de structs mediante field tags. Integra `go-playground/validator/v10`.

## Cuándo usarlo

Usa `ValidationModule` cuando necesites:

- Validar cuerpos de peticiones o DTOs antes de procesarlos
- Reglas declarativas mediante tags (`required`, `email`, `min`, `max`, etc.)
- Mensajes de error estructurados para respuestas de API
- Validadores personalizados reutilizables

## Configuración

No requiere variables de entorno.

## Referencia de API

### `ValidationService`

| Método | Firma | Descripción |
|--------|-------|-------------|
| `ValidateStruct` | `(s any) error` | Valida todos los campos anotados de un struct |
| `ValidateVar` | `(v any, tag string) error` | Valida un valor individual contra una o más reglas |
| `RegisterValidation` | `(tag string, fn validator.Func) error` | Registra una regla personalizada |
| `Errors` | `(err error) []ValidationError` | Convierte el error en una lista estructurada |

### `ValidationError`

```go
type ValidationError struct {
    Field   string // nombre del campo
    Tag     string // regla que falló
    Value   any    // valor recibido
    Message string // mensaje legible
}
```

### `ValidationPipe`

Middleware que valida automáticamente parámetros de ruta contra un struct.

### Tags comunes

| Tag | Ejemplo | Descripción |
|-----|---------|-------------|
| `required` | `validate:"required"` | El campo no puede estar vacío |
| `email` | `validate:"email"` | Formato de correo electrónico |
| `min` | `validate:"min=3"` | Longitud o valor mínimo |
| `max` | `validate:"max=100"` | Longitud o valor máximo |
| `len` | `validate:"len=10"` | Longitud exacta |
| `oneof` | `validate:"oneof=admin user"` | Valor dentro del conjunto |
| `url` | `validate:"url"` | URL válida |
| `numeric` | `validate:"numeric"` | Solo dígitos |
| `alphanum` | `validate:"alphanum"` | Solo letras y números |

## Uso práctico

### 1. Validar un DTO

```go
type CreateUserDTO struct {
    Name     string `json:"name"     validate:"required,min=2,max=100"`
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Role     string `json:"role"     validate:"required,oneof=admin user viewer"`
}

func (c *UserController) Create(ctx *nexgou.Context) {
    var dto CreateUserDTO
    ctx.Body(&dto)

    if err := c.validator.ValidateStruct(dto); err != nil {
        ctx.JSON(400, map[string]any{"errors": c.validator.Errors(err)})
        return
    }

    user := c.service.Create(dto)
    ctx.JSON(201, user)
}
```

### 2. Validar una variable individual

```go
if err := c.validator.ValidateVar(email, "required,email"); err != nil {
    return errors.New("correo inválido")
}
```

### 3. Regla personalizada

```go
// Registrar al inicializar el servicio
c.validator.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
    matched, _ := regexp.MatchString(`^[a-z0-9-]+$`, fl.Field().String())
    return matched
})

// Usar en un struct
type PostDTO struct {
    Slug string `json:"slug" validate:"required,slug"`
}
```

### 4. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.LogModule,
        nexgou.ValidationModule,
    },
    Providers: []any{NewUserController},
})
```
