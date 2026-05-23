package validation

import (
	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/core"
	"github.com/nexgou/server/src/logger"
)

// ValidationPipe validates a string value against a validation tag expression.
// It implements the nexgou.Pipe interface for use in route parameter validation.
//
// Example:
//
//	nexgou.Get("/users/:id", handler).Pipe("id", &validation.ValidationPipe{Tag: "required,uuid"})
type ValidationPipe struct {
	// Tag is the validator tag expression (e.g. "required,email").
	Tag string
	svc *ValidationService
}

// Transform validates value against the Tag expression.
// Returns the original string value unchanged if validation passes.
func (p *ValidationPipe) Transform(value string) (any, error) {
	if err := p.svc.ValidateVar(value, p.Tag); err != nil {
		return nil, common.NewBadRequestException("validation failed: " + err.Error())
	}
	return value, nil
}

// Module is a ready-to-use Nexgou module that registers and exports ValidationService.
//
// Usage:
//
//	var AppModule = nexgou.Module(nexgou.ModuleOptions{
//	    Imports: []nexgou.IModule{nexgou.LogModule, validation.Module},
//	})
var Module common.IModule = core.NewModule(common.ModuleOptions{
	Imports: []common.IModule{
		logger.LogModule,
	},
	Providers: []any{NewValidationService},
	Exports:   []any{NewValidationService},
})
