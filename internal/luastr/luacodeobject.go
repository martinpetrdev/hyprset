package luastr

import (
	"fmt"
	"strconv"
	"strings"
)

type LuaCodeObject interface {
	String() (string, error)
}

type FuncCall struct {
	name string
	args []LuaCodeObject
}

func (s *LuaStringifier) NewCall(name string, args []LuaCodeObject) {
	o := &FuncCall{name: name, args: args}
	s.objects = append(s.objects, o)
}

func (o FuncCall) String() (string, error) {
	var b strings.Builder

	var argStrings []string
	for _, arg := range o.args {
		argStr, err := arg.String()
		if err != nil {
			return "", err
		}

		argStrings = append(argStrings, argStr)
	}

	fmt.Fprintf(&b, "%s(%s)", o.name, strings.Join(argStrings, ", "))

	return b.String(), nil
}

type Comment struct {
	text string
}

func (s *LuaStringifier) NewComment(text string) {
	o := &Comment{text: text}
	s.objects = append(s.objects, o)
}

func (o Comment) String() (string, error) {
	return fmt.Sprintf("-- %s", o.text), nil
}

type Object struct {
	fields map[string]LuaCodeObject
}

func (s *LuaStringifier) NewObject(fields map[string]LuaCodeObject) Object {
	o := Object{fields: fields}

	return o
}

func (o Object) String() (string, error) {
	var b strings.Builder

	b.WriteString("{\n")

	for key, value := range o.fields {
		fieldStr, err := value.String()
		if err != nil {
			return "", err
		}

		fmt.Fprintf(&b, "  %s = %s,\n", key, fieldStr)
	}

	b.WriteString("}")

	return b.String(), nil
}

type String struct {
	value string
}

func (s *LuaStringifier) NewString(value string) String {
	o := String{value: value}

	return o
}

func (o String) String() (string, error) {
	return strconv.Quote(o.value), nil
}
