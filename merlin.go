package merlin

import (
	"errors"
	"reflect"
	"strings"

	"github.com/kamora/gofix"
	"github.com/kamora/utl"
)

type Tag struct {
	Name  string
	Value string
}

// Get returns the struct field value by its string name
// and returns an error if the field does not exist.
func Get[T any](target interface{}, name string) (T, error) {
	var result T
	t := reflect.TypeOf(target)

	if t.Kind() == reflect.Ptr {
		return Get[T](reflect.ValueOf(target).Elem().Interface(), name)
	}

	if t.Kind() != reflect.Struct {
		return result, errors.New("invalid type")
	}

	for i := 0; i < t.NumField(); i++ {
		if !t.Field(i).IsExported() {
			continue
		}

		if t.Field(i).Anonymous {
			if result, err := Get[T](reflect.ValueOf(target).Field(i).Interface(), name); err == nil {
				return result, err
			}
		}

		if t.Field(i).Name == name {
			if result, ok := reflect.ValueOf(target).Field(i).Interface().(T); ok {
				return result, nil
			}
		}
	}

	return result, errors.New("undefined field")
}

// Through iterates through structure fields calling a callback function on each.
func Through(t reflect.Type, handler func(name string, field reflect.StructField) (bool, error)) error {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return errors.New("invalid type")
	}

	var (
		err  error
		done bool
	)

	for i := 0; i < t.NumField(); i++ {
		if !t.Field(i).IsExported() {
			continue
		}

		if t.Field(i).Anonymous {

			if err = Through(t.Field(i).Type, handler); err != nil {
				return err
			}

			continue
		}

		if done, err = handler(t.Field(i).Name, t.Field(i)); err != nil {
			return err
		}

		if done {
			return nil
		}
	}

	return nil
}

// Tags returns a list of key-value [utl.KeyValuePair] pairs
// represent struct field names and associated tags filtered by the given mask.
func Tags(t reflect.Type, mask string) (map[string][]*utl.KeyValuePair[string, string], error) {
	result := make(map[string][]*utl.KeyValuePair[string, string])

	return result, Through(t, func(name string, field reflect.StructField) (bool, error) {
		if tag := field.Tag.Get(mask); tag != "" {

			for _, content := range strings.Split(tag, ";") {
				result[field.Name] = append(result[field.Name], utl.Pair[string, string](gofix.Cut(content, ":")))
			}
		}

		return false, nil
	})
}

// TypeOf returns the reflection [reflect.Type] that represents the struct field.
func TypeOf(t reflect.Type, name string) (reflect.Type, error) {
	var result reflect.Type

	err := Through(t, func(target string, field reflect.StructField) (bool, error) {
		if name == target {
			result = field.Type
		}

		return result != nil, nil
	})

	if err != nil {
		return nil, err
	}

	if result == nil {
		return nil, errors.New("undefined field")
	}

	return result, nil
}

// Castable checks if the reflected type can be treated as a list of given kinds.
// The pointers are treated as their values automatically.
func Castable(target reflect.Type, kinds ...reflect.Kind) bool {
	for _, kind := range kinds {

		if target.Kind() == kind {
			return true
		}

		if target.Kind() == reflect.Ptr && target.Elem().Kind() == kind {
			return true
		}
	}

	return false
}

// Iterate iterates through a slice or an array
func Iterate(target interface{}, handler func(v interface{}, index int) error) error {
	v := reflect.ValueOf(target)

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return handler(target, 0)
	}

	for i := 0; i < v.Len(); i++ {
		if err := handler(v.Index(i).Interface(), i); err != nil {
			return err
		}
	}

	return nil
}
