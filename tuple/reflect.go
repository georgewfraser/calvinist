package tuple

import (
	"reflect"
)

func Reflect(value interface{}) Column {
	return reflectType(reflect.TypeOf(value))
}

func reflectType(t reflect.Type) Column {
	switch t.Kind() {
	case reflect.Bool:
		return Column{Type: BOOL}
	case reflect.Int64:
		return Column{Type: INT64}
	case reflect.Float64:
		return Column{Type: DOUBLE}
	case reflect.String:
		return Column{Type: STRING}
	case reflect.Slice:
		switch t.Elem().Kind() {
		case reflect.Uint8:
			return Column{Type: BYTES}
		default:
			elem := reflectType(t.Elem())
			return Column{Type: ARRAY, Array: &elem}
		}
	case reflect.Struct:
		if t.PkgPath() == "time" && t.Name() == "Time" {
			return Column{Type: TIMESTAMP}
		}
		fields := make(Schema, t.NumField())
		for i := range fields {
			fields[i] = reflectType(t.Field(i).Type)
		}
		return Column{Type: STRUCT, Struct: fields}
	// case reflect.Date:
	// 	return Column{Type: DATE}
	// case reflect.Timestamp:
	// 	return Column{Type: TIMESTAMP}
	// case reflect.Enum:
	// 	return Column{Type: ENUM}
	// case reflect.Numeric:
	// 	return Column{Type: NUMERIC}
	// case reflect.Struct:
	// 	return Column{Type: STRUCT}
	// case reflect.Array:
	// 	return Column{Type: ARRAY}
	default:
		panic(t.Kind())
	}
}
