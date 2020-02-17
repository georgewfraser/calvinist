package tuple

import (
	"reflect"
)

func Reflect(value interface{}) Type {
	return reflectType(reflect.TypeOf(value))
}

func reflectType(t reflect.Type) Type {
	switch t.Kind() {
	case reflect.Bool:
		return Type{Kind: BOOL}
	case reflect.Int64:
		return Type{Kind: INT64}
	case reflect.Float64:
		return Type{Kind: DOUBLE}
	case reflect.String:
		return Type{Kind: STRING}
	case reflect.Slice:
		switch t.Elem().Kind() {
		case reflect.Uint8:
			return Type{Kind: BYTES}
		default:
			elem := reflectType(t.Elem())
			return Type{Kind: ARRAY, Array: &elem}
		}
	case reflect.Struct:
		if t.PkgPath() == "time" && t.Name() == "Time" {
			return Type{Kind: TIMESTAMP}
		}
		fields := make([]Type, t.NumField())
		for i := range fields {
			fields[i] = reflectType(t.Field(i).Type)
		}
		return Type{Kind: STRUCT, Struct: fields}
	// case reflect.Date:
	// 	return Type{Kind: DATE}
	// case reflect.Timestamp:
	// 	return Type{Kind: TIMESTAMP}
	// case reflect.Enum:
	// 	return Type{Kind: ENUM}
	// case reflect.Numeric:
	// 	return Type{Kind: NUMERIC}
	// case reflect.Struct:
	// 	return Type{Kind: STRUCT}
	// case reflect.Array:
	// 	return Type{Kind: ARRAY}
	default:
		panic(t.Kind())
	}
}
