package report

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

const MaxBindingExpressions = 64

var bindingTokens = regexp.MustCompile(`\[[^\]\r\n]+\]|"[^"\r\n]*"|[0-9]+(?:\.[0-9]+)?|[^\s\p{Z}\x{FEFF}\x{000B}]`)
var bindingNumber = regexp.MustCompile(`^[+-]?(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)
var bindingPrecedence = map[string]int{"&": 1, "+": 2, "-": 2, "*": 3, "/": 3}

type bindingValue struct {
	text  string
	valid bool
}

type BindingExpression func(map[string]string) bindingValue

type bindingParser struct {
	tokens []string
	at     int
	fields map[string]bool
}

func ParseBindingExpression(source string, fields map[string]bool) (BindingExpression, error) {
	if len(utf16.Encode([]rune(source))) > 2000 {
		return nil, fmt.Errorf("绑定表达式过长")
	}
	tokens := bindingTokens.FindAllString(source, 251)
	if len(tokens) > 250 {
		return nil, fmt.Errorf("绑定表达式过于复杂")
	}
	parser := bindingParser{tokens: tokens, fields: fields}
	evaluate, err := parser.expression(1)
	if err != nil {
		return nil, err
	}
	if parser.at != len(tokens) {
		return nil, fmt.Errorf("请检查绑定表达式的运算符和括号")
	}
	return evaluate, nil
}

func (parser *bindingParser) peek() string {
	if parser.at == len(parser.tokens) {
		return ""
	}
	return parser.tokens[parser.at]
}

func (parser *bindingParser) expression(minimum int) (BindingExpression, error) {
	left, err := parser.operand()
	if err != nil {
		return nil, err
	}
	for {
		operator := parser.peek()
		precedence := bindingPrecedence[operator]
		if precedence < minimum {
			return left, nil
		}
		parser.at++
		right, err := parser.expression(precedence + 1)
		if err != nil {
			return nil, err
		}
		previous := left
		left = func(record map[string]string) bindingValue {
			return calculateBinding(operator, previous(record), right(record))
		}
	}
}

func (parser *bindingParser) operand() (BindingExpression, error) {
	token := parser.peek()
	if token == "" {
		return nil, fmt.Errorf("请输入字段、数字、双引号文本或括号")
	}
	parser.at++
	switch {
	case token == "(":
		evaluate, err := parser.expression(1)
		if err != nil {
			return nil, err
		}
		if parser.peek() != ")" {
			return nil, fmt.Errorf("绑定表达式缺少右括号")
		}
		parser.at++
		return evaluate, nil
	case token == "-":
		operand, err := parser.expression(4)
		if err != nil {
			return nil, err
		}
		return func(record map[string]string) bindingValue {
			return calculateBinding("-", bindingValue{"0", true}, operand(record))
		}, nil
	case strings.HasPrefix(token, "[") && strings.HasSuffix(token, "]"):
		field := token[1 : len(token)-1]
		if !parser.fields[field] {
			return nil, fmt.Errorf("数据源中没有字段 %s", field)
		}
		return func(record map[string]string) bindingValue {
			value := record[field]
			return bindingValue{value, trimBindingSpace(value) != ""}
		}, nil
	case strings.HasPrefix(token, `"`) && len(token) >= 2:
		return func(map[string]string) bindingValue { return bindingValue{token[1 : len(token)-1], true} }, nil
	case token[0] >= '0' && token[0] <= '9':
		number, ok := numericBinding(token)
		return func(map[string]string) bindingValue { return formattedBinding(number, ok) }, nil
	default:
		return nil, fmt.Errorf("请输入字段、数字、双引号文本或括号")
	}
}

func trimBindingSpace(value string) string {
	return strings.TrimFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
}

func numericBinding(value string) (float64, bool) {
	value = trimBindingSpace(value)
	if bindingNumber.MatchString(value) {
		number, err := strconv.ParseFloat(value, 64)
		return number, err == nil && !math.IsInf(number, 0)
	}
	if len(value) > 2 && value[0] == '0' {
		base := map[byte]int{'x': 16, 'b': 2, 'o': 8}[value[1]|32]
		if base != 0 {
			number, err := strconv.ParseUint(value[2:], base, 64)
			return float64(number), err == nil
		}
	}
	return 0, false
}

func formattedBinding(number float64, valid bool) bindingValue {
	if !valid || math.IsInf(number, 0) || math.IsNaN(number) {
		return bindingValue{}
	}
	if number == 0 {
		return bindingValue{"0", true}
	}
	magnitude := math.Abs(number)
	if magnitude >= 1e21 || magnitude < 1e-6 {
		text := strconv.FormatFloat(number, 'e', -1, 64)
		return bindingValue{strings.Replace(text, "e-0", "e-", 1), true}
	}
	return bindingValue{strconv.FormatFloat(number, 'f', -1, 64), true}
}

func calculateBinding(operator string, left, right bindingValue) bindingValue {
	if !left.valid || !right.valid {
		return bindingValue{}
	}
	if operator == "&" {
		return bindingValue{left.text + right.text, true}
	}
	first, firstOK := numericBinding(left.text)
	second, secondOK := numericBinding(right.text)
	if !firstOK || !secondOK {
		return bindingValue{}
	}
	switch operator {
	case "+":
		return formattedBinding(first+second, true)
	case "-":
		return formattedBinding(first-second, true)
	case "*":
		return formattedBinding(first*second, true)
	default:
		return formattedBinding(first/second, second != 0)
	}
}

func ExpandBindingExpressions(expressions map[string]string, fields []string, records []map[string]string) ([]string, []map[string]string, error) {
	if len(expressions) == 0 {
		return fields, records, nil
	}
	if len(expressions) > MaxBindingExpressions {
		return nil, nil, fmt.Errorf("工作表的绑定表达式超过 %d 项", MaxBindingExpressions)
	}
	sourceFields := make(map[string]bool, len(fields))
	for _, field := range fields {
		sourceFields[field] = true
	}
	renderFields := append([]string(nil), fields...)
	compiled := make(map[string]BindingExpression, len(expressions))
	for key, expression := range expressions {
		if !strings.HasPrefix(key, "__computed_") || len(key) > 50 || sourceFields[key] {
			return nil, nil, fmt.Errorf("绑定表达式的字段标识无效")
		}
		evaluate, err := ParseBindingExpression(expression, sourceFields)
		if err != nil {
			return nil, nil, fmt.Errorf("%s：%w", key, err)
		}
		compiled[key] = evaluate
		renderFields = append(renderFields, key)
	}
	result := make([]map[string]string, len(records))
	for index, record := range records {
		values := make(map[string]string, len(record)+len(compiled))
		for key, value := range record {
			values[key] = value
		}
		for key, evaluate := range compiled {
			values[key] = evaluate(record).text
		}
		result[index] = values
	}
	return renderFields, result, nil
}
