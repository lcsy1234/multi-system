package filter

import (
	"reflect"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

// TagName is the struct tag read by BuildFilter.
const TagName = "filter"

const (
	opEq   = "eq"
	opNot  = "not"
	opLt   = "lt"
	opLte  = "lte"
	opGt   = "gt"
	opGte  = "gte"
	opIn   = "in"
	opLike = "like"
)

// BuildFilter applies the conditions declared by the `filter` tags of input
// to the model. input may be a struct or a pointer to one; nil and zero fields
// are ignored, so an empty filter leaves the model unchanged.
//
// Tag syntax: `filter:"<op>"` or `filter:"<op>,<column>"`. The column defaults
// to the snake_case field name; `filter:"-"` skips a field entirely. Fields
// without a `filter` tag are ignored on purpose: only declared conditions
// participate, which keeps request structs with unrelated fields safe.
//
// Supported operators: eq (default), not, lt, lte, gt, gte, in, like.
func BuildFilter(input any, m *gdb.Model) *gdb.Model {
	if m == nil {
		return nil
	}
	condition := buildCondition(input)
	if len(condition) == 0 {
		return m
	}
	return m.Where(condition)
}

// buildCondition converts filter-tagged struct fields into a WHERE map.
func buildCondition(input any) g.Map {
	if input == nil {
		return nil
	}
	value := reflect.ValueOf(input)
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil
	}

	condition := g.Map{}
	valueType := value.Type()
	for i := 0; i < valueType.NumField(); i++ {
		structField := valueType.Field(i)
		// Unexported fields cannot be read safely and never carry tags.
		if structField.PkgPath != "" {
			continue
		}
		rawTag, ok := structField.Tag.Lookup(TagName)
		if !ok {
			continue
		}
		op, column, ok := parseTag(rawTag, structField.Name)
		if !ok {
			continue
		}

		fieldValue := value.Field(i)
		if fieldValue.IsZero() {
			continue
		}
		for fieldValue.Kind() == reflect.Pointer {
			fieldValue = fieldValue.Elem()
		}

		switch op {
		case opEq:
			// Empty strings are not meaningful equality filters.
			if fieldValue.Kind() == reflect.String && fieldValue.String() == "" {
				continue
			}
			condition[column+" = ?"] = fieldValue.Interface()
		case opNot:
			if fieldValue.Kind() == reflect.String && fieldValue.String() == "" {
				continue
			}
			condition[column+" != ?"] = fieldValue.Interface()
		case opLt:
			condition[column+" < ?"] = fieldValue.Interface()
		case opLte:
			condition[column+" <= ?"] = fieldValue.Interface()
		case opGt:
			condition[column+" > ?"] = fieldValue.Interface()
		case opGte:
			condition[column+" >= ?"] = fieldValue.Interface()
		case opIn:
			switch fieldValue.Kind() {
			case reflect.Slice, reflect.Array:
				if fieldValue.Len() == 0 {
					continue
				}
				condition[column+" IN (?)"] = fieldValue.Interface()
			default:
				continue
			}
		case opLike:
			if fieldValue.Kind() != reflect.String || fieldValue.String() == "" {
				continue
			}
			condition[column+" LIKE ?"] = "%" + escapeLike(fieldValue.String()) + "%"
		default:
			// Unknown operator: ignore rather than fail the request.
			continue
		}
	}
	if len(condition) == 0 {
		return nil
	}
	return condition
}

// By adapts a filter struct to a QueryBuilder, so it composes with the DAO
// helpers:
//
//	dao.DemoItem.List(ctx, &items, filter.By(req.ListItemsFilter), &filter.Limiter{Limit: 20})
func By(input any) QueryBuilder {
	return QueryBuilderFunc(func(m *gdb.Model) *gdb.Model {
		return BuildFilter(input, m)
	})
}

// parseTag splits `filter:"op,column"` and reports whether the field should
// participate in the query.
func parseTag(rawTag, fieldName string) (op, column string, ok bool) {
	parts := strings.Split(rawTag, ",")
	op = strings.TrimSpace(parts[0])
	if op == "-" {
		return "", "", false
	}
	if op == "" {
		op = opEq
	}
	column = gstr.CaseSnake(fieldName)
	if len(parts) > 1 {
		if custom := strings.TrimSpace(parts[1]); custom != "" {
			column = custom
		}
	}
	return op, column, true
}

// escapeLike escapes LIKE wildcards so user input is matched literally.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
