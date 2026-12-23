package diff

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// TestEmpty_CoversEveryField sets each field of each diff type on its own and
// checks what Empty says: a field that is part of the output is a change, and
// a field that is not, excluded from the output or unexported, is context.
func TestEmpty_CoversEveryField(t *testing.T) {
	for _, diffType := range diffTypes() {
		t.Run(diffType.Name(), func(t *testing.T) {
			// A ValueDiff exists only for a pair of values that differ, so it is a change even when both are nil.
			if diffType != reflect.TypeFor[ValueDiff]() {
				require.True(t, isEmpty(reflect.New(diffType)), "the zero value is empty")
			}

			for i := range diffType.NumField() {
				field := diffType.Field(i)
				diff := reflect.New(diffType)
				setNonZero(diff.Elem().Field(i))

				isOutput := field.IsExported() && field.Tag.Get("json") != "-"
				require.Equal(t, !isOutput, isEmpty(diff), "field %s", field.Name)
			}
		})
	}
}

func isEmpty(diff reflect.Value) bool {
	return diff.Interface().(IDiff).Empty()
}

// diffTypes returns the struct types that a Diff can hold and that have an Empty method.
func diffTypes() []reflect.Type {
	seen := map[reflect.Type]bool{}
	result := []reflect.Type{}

	var visit func(t reflect.Type)
	visit = func(t reflect.Type) {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map:
			visit(t.Elem())
			return
		case reflect.Struct:
		default:
			return
		}

		if seen[t] || t.PkgPath() != reflect.TypeFor[Diff]().PkgPath() {
			return
		}
		seen[t] = true

		if reflect.PointerTo(t).Implements(reflect.TypeFor[IDiff]()) {
			result = append(result, t)
		}
		for field := range t.Fields() {
			visit(field.Type)
		}
	}
	visit(reflect.TypeFor[Diff]())

	return result
}

// setNonZero gives the field a value that differs from its zero value.
func setNonZero(field reflect.Value) {
	// an unexported field is read-only through reflection
	field = reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()

	switch field.Kind() {
	case reflect.Pointer:
		field.Set(reflect.New(field.Type().Elem()))
	case reflect.Slice:
		field.Set(reflect.MakeSlice(field.Type(), 1, 1))
	case reflect.Map:
		field.Set(reflect.MakeMapWithSize(field.Type(), 1))
		field.SetMapIndex(reflect.Zero(field.Type().Key()), reflect.Zero(field.Type().Elem()))
	case reflect.Struct:
		setNonZero(field.Field(0))
	case reflect.Bool:
		field.SetBool(true)
	case reflect.Int:
		field.SetInt(1)
	case reflect.String:
		field.SetString("value")
	case reflect.Interface:
		field.Set(reflect.ValueOf("value"))
	default:
		panic("setNonZero: no value for a field of kind " + field.Kind().String())
	}
}
