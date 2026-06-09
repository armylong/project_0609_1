package validator

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Validator struct {
	Errors []ValidationError
}

func New() *Validator {
	return &Validator{Errors: make([]ValidationError, 0)}
}

func (v *Validator) Required(field, value, message string) *Validator {
	if strings.TrimSpace(value) == "" {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s不能为空", field)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) MinLength(field, value string, minLen int, message string) *Validator {
	if len(strings.TrimSpace(value)) < minLen {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s长度不能小于%d", field, minLen)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) MaxLength(field, value string, maxLen int, message string) *Validator {
	if len(value) > maxLen {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s长度不能超过%d", field, maxLen)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) Email(field, value, message string) *Validator {
	if value == "" {
		return v
	}
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, value)
	if !matched {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s格式不正确", field)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) Phone(field, value, message string) *Validator {
	if value == "" {
		return v
	}
	pattern := `^1[3-9]\d{9}$`
	matched, _ := regexp.MatchString(pattern, value)
	if !matched {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s格式不正确", field)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) In(field, value string, options []string, message string) *Validator {
	found := false
	for _, opt := range options {
		if value == opt {
			found = true
			break
		}
	}
	if !found {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s的值不合法", field)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) MinInt(field string, value, min int, message string) *Validator {
	if value < min {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s不能小于%d", field, min)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) MaxInt(field string, value, max int, message string) *Validator {
	if value > max {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s不能大于%d", field, max)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) MinFloat(field string, value, min float64, message string) *Validator {
	if value < min {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s不能小于%.2f", field, min)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) PositiveInt(field string, value int, message string) *Validator {
	if value <= 0 {
		msg := message
		if msg == "" {
			msg = fmt.Sprintf("%s必须为正整数", field)
		}
		v.Errors = append(v.Errors, ValidationError{Field: field, Message: msg})
	}
	return v
}

func (v *Validator) HasErrors() bool {
	return len(v.Errors) > 0
}

func (v *Validator) GetErrors() []ValidationError {
	return v.Errors
}

func ValidateStruct(s interface{}) []ValidationError {
	v := New()
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)

		tag := field.Tag.Get("validate")
		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")
		fieldName := field.Tag.Get("json")
		if fieldName == "" {
			fieldName = field.Name
		} else {
			fieldName = strings.Split(fieldName, ",")[0]
		}

		for _, rule := range rules {
			parts := strings.SplitN(rule, "=", 2)
			ruleName := parts[0]
			ruleValue := ""
			if len(parts) > 1 {
				ruleValue = parts[1]
			}

			switch ruleName {
			case "required":
				if isZero(fieldVal) {
					v.Errors = append(v.Errors, ValidationError{
						Field:   fieldName,
						Message: fmt.Sprintf("%s不能为空", fieldName),
					})
				}
			case "min":
				switch fieldVal.Kind() {
				case reflect.String:
					if len(fieldVal.String()) < parseInt(ruleValue, 0) {
						v.Errors = append(v.Errors, ValidationError{
							Field:   fieldName,
							Message: fmt.Sprintf("%s长度不能小于%s", fieldName, ruleValue),
						})
					}
				case reflect.Int, reflect.Int64:
					if fieldVal.Int() < int64(parseInt(ruleValue, 0)) {
						v.Errors = append(v.Errors, ValidationError{
							Field:   fieldName,
							Message: fmt.Sprintf("%s不能小于%s", fieldName, ruleValue),
						})
					}
				}
			case "max":
				switch fieldVal.Kind() {
				case reflect.String:
					if len(fieldVal.String()) > parseInt(ruleValue, 0) {
						v.Errors = append(v.Errors, ValidationError{
							Field:   fieldName,
							Message: fmt.Sprintf("%s长度不能超过%s", fieldName, ruleValue),
						})
					}
				case reflect.Int, reflect.Int64:
					if fieldVal.Int() > int64(parseInt(ruleValue, 0)) {
						v.Errors = append(v.Errors, ValidationError{
							Field:   fieldName,
							Message: fmt.Sprintf("%s不能大于%s", fieldName, ruleValue),
						})
					}
				}
			case "email":
				if fieldVal.Kind() == reflect.String && fieldVal.String() != "" {
					pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
					matched, _ := regexp.MatchString(pattern, fieldVal.String())
					if !matched {
						v.Errors = append(v.Errors, ValidationError{
							Field:   fieldName,
							Message: fmt.Sprintf("%s格式不正确", fieldName),
						})
					}
				}
			}
		}
	}

	return v.Errors
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int64, reflect.Int32:
		return v.Int() == 0
	case reflect.Float64, reflect.Float32:
		return v.Float() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return v.IsZero()
	}
}

func parseInt(s string, defaultVal int) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	if result == 0 {
		return defaultVal
	}
	return result
}
