package generator

import (
	"strings"
	"text/template"
)

func init() {
	register(Language{Name: "php", Funcs: template.FuncMap{
		"phpType":  phpType,
		"phpDoc":   phpDoc,
		"phpRead":  phpRead,
		"phpShape": phpShape,
		"phpProp":  phpProp,
		"phpName":  phpName,
		"phpClass": phpClass,
		"phpQuery": phpQuery,
	}, ModelFile: phpClass})
}

// phpType is a property's declared PHP type.
func phpType(f *Field) string {
	var base string
	switch f.Type.Kind {
	case "string":
		base = "string"
	case "integer":
		base = "int"
	case "number":
		base = "float"
	case "boolean":
		base = "bool"
	case "model":
		base = phpClass(f.Type.Model)
	case "array", "map":
		base = "array"
	default:
		base = "mixed"
	}
	if (f.Nullable || !f.Required) && base != "mixed" {
		return "?" + base
	}
	return base
}

// phpDoc is a type as phpdoc and PHPStan read it: lists, maps and the
// allowed values of a string.
func phpDoc(t *TypeRef) string {
	switch t.Kind {
	case "string":
		if len(t.Enum) > 0 {
			values := make([]string, len(t.Enum))
			for i, value := range t.Enum {
				values[i] = "'" + value + "'"
			}
			return strings.Join(values, "|")
		}
		return "string"
	case "integer":
		return "int"
	case "number":
		return "float"
	case "boolean":
		return "bool"
	case "model":
		return phpClass(t.Model)
	case "file":
		return "\\Kuaa\\File"
	case "array":
		return "list<" + phpDoc(t.Items) + ">"
	case "map":
		return "array<string, " + phpDoc(t.Items) + ">"
	}
	return "mixed"
}

// phpRead is the expression that reads a field out of the API's array: a
// nested model is built, anything else is taken as it is.
func phpRead(f *Field) string {
	value := "$data['" + f.Wire + "']"
	convert := phpConvert(f.Type, value)
	switch {
	case f.Required && !f.Nullable && convert != "":
		return convert
	case f.Required && !f.Nullable:
		return value
	case convert != "":
		return "isset(" + value + ") ? " + convert + " : null"
	}
	return value + " ?? null"
}

func phpConvert(t *TypeRef, expr string) string {
	switch t.Kind {
	case "model":
		return phpClass(t.Model) + "::fromArray(" + expr + ")"
	case "array":
		// array_map keeps the keys of what it maps; a list<T> needs them
		// renumbered from zero.
		if inner := phpConvert(t.Items, "$item"); inner != "" {
			return "array_values(array_map(static fn (array $item) => " + inner + ", " + expr + "))"
		}
	case "map":
		// A map's keys are its meaning: array_map keeps them.
		if inner := phpConvert(t.Items, "$item"); inner != "" {
			return "array_map(static fn (array $item) => " + inner + ", " + expr + ")"
		}
	}
	return ""
}

// phpShape is a request body as a PHPStan array shape. A body is an array in
// PHP, not an object, so a model nested in it is written out as a shape too:
// the request models are not classes, and naming one would point PHPStan at a
// class that does not exist.
func phpShape(ir *IR, m *Model) string {
	return phpShapeOf(ir, m, map[string]bool{})
}

func phpShapeOf(ir *IR, m *Model, open map[string]bool) string {
	open[m.Name] = true
	defer delete(open, m.Name)
	fields := make([]string, len(m.Fields))
	for i, f := range m.Fields {
		optional := ""
		if !f.Required {
			optional = "?"
		}
		typ := phpInputDoc(ir, f.Type, open)
		if f.Nullable {
			typ += "|null"
		}
		fields[i] = f.Wire + optional + ": " + typ
	}
	return "array{" + strings.Join(fields, ", ") + "}"
}

// phpInputDoc is phpDoc for a type inside a request body: a nested model
// becomes its shape. A model that contains itself falls back to a plain array,
// since a shape cannot be written without end.
func phpInputDoc(ir *IR, t *TypeRef, open map[string]bool) string {
	switch t.Kind {
	case "model":
		if open[t.Model] {
			return "array<string, mixed>"
		}
		for _, model := range ir.Models {
			if model.Name == t.Model {
				return phpShapeOf(ir, model, open)
			}
		}
	case "array":
		return "list<" + phpInputDoc(ir, t.Items, open) + ">"
	case "map":
		return "array<string, " + phpInputDoc(ir, t.Items, open) + ">"
	}
	return phpDoc(t)
}

// phpProp is the docblock over a promoted property: its description and,
// when the declared type says less, its phpdoc type.
func phpProp(f *Field) string {
	var lines []string
	if text := strings.TrimSpace(f.Description); text != "" {
		lines = append(lines, text)
	}
	if f.Type.Kind == "array" || f.Type.Kind == "map" || len(f.Type.Enum) > 0 {
		typ := phpDoc(f.Type)
		if f.Nullable || !f.Required {
			typ += "|null"
		}
		lines = append(lines, "@var "+typ)
	}
	const indent = "        "
	switch len(lines) {
	case 0:
		return ""
	case 1:
		return indent + "/** " + lines[0] + " */\n"
	}
	return indent + "/**\n" + indent + " * " + strings.Join(lines, "\n"+indent+" * ") + "\n" + indent + " */\n"
}

// phpName writes customer_id as customerId: PHP's camel case keeps an
// acronym in lower case, as PSR-12 code does.
func phpName(wire string) string {
	parts := strings.FieldsFunc(wire, func(r rune) bool { return r == '_' || r == '-' })
	for i, part := range parts {
		if i > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

// phpReserved are names PHP refuses for a class.
var phpReserved = map[string]bool{"Case": true, "List": true, "Match": true, "Default": true, "Enum": true, "Function": true, "Class": true, "Array": true}

// phpClass is a model's class name: its own, or with Model after it where
// PHP reserves the word (case, list, match…).
func phpClass(name string) string {
	if phpReserved[name] {
		return name + "Model"
	}
	return name
}

// phpQuery is a query parameter's type in a PHPStan array shape.
func phpQuery(t *TypeRef) string {
	if t.Kind == "array" {
		return "list<string>"
	}
	return phpDoc(t)
}
