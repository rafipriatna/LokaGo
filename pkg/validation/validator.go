package validation

import (
	"fmt"
	"net/mail"
	"reflect"
	"strings"
)

// Rule validates a value.
type Rule interface {
	Validate(field string, value any) *FieldError
}

// FieldError is a validation error for a single field/rule.
type FieldError struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func (e *FieldError) Error() string { return e.Message }

// Errors is a collection of validation errors.
type Errors []*FieldError

func (e Errors) Error() string {
	if len(e) == 0 {
		return ""
	}
	parts := make([]string, 0, len(e))
	for _, fe := range e {
		parts = append(parts, fe.Error())
	}
	return strings.Join(parts, "; ")
}

func (e Errors) Has() bool { return len(e) > 0 }

// Map is a field->rules mapping.
type Map map[string][]Rule

// Validate validates a struct or map[string]any against rules.
func Validate(input any, rules Map) error {
	var errs Errors
	values := toValueMap(input)
	for field, rs := range rules {
		val, _ := values[field]
		for _, rule := range rs {
			if fe := rule.Validate(field, val); fe != nil {
				errs = append(errs, fe)
			}
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func toValueMap(input any) map[string]any {
	out := map[string]any{}
	if input == nil {
		return out
	}
	switch v := input.(type) {
	case map[string]any:
		return v
	}
	rv := reflect.ValueOf(input)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return out
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		name := f.Tag.Get("json")
		if name == "" || name == "-" {
			name = f.Name
		} else {
			name = strings.Split(name, ",")[0]
		}
		out[name] = rv.Field(i).Interface()
		// also allow field name
		out[f.Name] = rv.Field(i).Interface()
	}
	return out
}

// --- Rules ---

type requiredRule struct{}

func Required() Rule { return requiredRule{} }

func (requiredRule) Validate(field string, value any) *FieldError {
	if isEmpty(value) {
		return &FieldError{Field: field, Rule: "required", Message: fmt.Sprintf("%s is required", field)}
	}
	return nil
}

type stringRule struct{}

func String() Rule { return stringRule{} }

func (stringRule) Validate(field string, value any) *FieldError {
	if value == nil || isEmpty(value) {
		return nil
	}
	if _, ok := value.(string); !ok {
		return &FieldError{Field: field, Rule: "string", Message: fmt.Sprintf("%s must be a string", field)}
	}
	return nil
}

type minRule struct{ n int }

func Min(n int) Rule { return minRule{n: n} }

func (r minRule) Validate(field string, value any) *FieldError {
	if value == nil || isEmpty(value) {
		return nil
	}
	switch v := value.(type) {
	case string:
		if len([]rune(v)) < r.n {
			return &FieldError{Field: field, Rule: "min", Message: fmt.Sprintf("%s must be at least %d characters", field, r.n)}
		}
	case int:
		if v < r.n {
			return &FieldError{Field: field, Rule: "min", Message: fmt.Sprintf("%s must be at least %d", field, r.n)}
		}
	case float64:
		if v < float64(r.n) {
			return &FieldError{Field: field, Rule: "min", Message: fmt.Sprintf("%s must be at least %d", field, r.n)}
		}
	}
	return nil
}

type maxRule struct{ n int }

func Max(n int) Rule { return maxRule{n: n} }

func (r maxRule) Validate(field string, value any) *FieldError {
	if value == nil || isEmpty(value) {
		return nil
	}
	switch v := value.(type) {
	case string:
		if len([]rune(v)) > r.n {
			return &FieldError{Field: field, Rule: "max", Message: fmt.Sprintf("%s must be at most %d characters", field, r.n)}
		}
	case int:
		if v > r.n {
			return &FieldError{Field: field, Rule: "max", Message: fmt.Sprintf("%s must be at most %d", field, r.n)}
		}
	}
	return nil
}

type emailRule struct{}

func Email() Rule { return emailRule{} }

func (emailRule) Validate(field string, value any) *FieldError {
	if value == nil || isEmpty(value) {
		return nil
	}
	s, ok := value.(string)
	if !ok {
		return &FieldError{Field: field, Rule: "email", Message: fmt.Sprintf("%s must be a valid email", field)}
	}
	if _, err := mail.ParseAddress(s); err != nil {
		return &FieldError{Field: field, Rule: "email", Message: fmt.Sprintf("%s must be a valid email", field)}
	}
	return nil
}

// Chain allows rules.Required().String().Min(3) style.
type Chain struct{ rules []Rule }

func R() *Chain                   { return &Chain{} }
func (c *Chain) Required() *Chain { c.rules = append(c.rules, Required()); return c }
func (c *Chain) String() *Chain   { c.rules = append(c.rules, String()); return c }
func (c *Chain) Email() *Chain    { c.rules = append(c.rules, Email()); return c }
func (c *Chain) Min(n int) *Chain { c.rules = append(c.rules, Min(n)); return c }
func (c *Chain) Max(n int) *Chain { c.rules = append(c.rules, Max(n)); return c }
func (c *Chain) Rules() []Rule    { return c.rules }

// ValidateValue validates a single value with a chain.
func (c *Chain) Validate(field string, value any) Errors {
	var errs Errors
	for _, r := range c.rules {
		if fe := r.Validate(field, value); fe != nil {
			errs = append(errs, fe)
		}
	}
	return errs
}

func isEmpty(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String:
		return strings.TrimSpace(rv.String()) == ""
	case reflect.Slice, reflect.Map, reflect.Array:
		return rv.Len() == 0
	case reflect.Pointer, reflect.Interface:
		return rv.IsNil()
	}
	return false
}
