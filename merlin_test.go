package merlin

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

type T1 struct {
	Title      string `rules:"alias:title;required"`
	Experience float32
}

type t2 struct {
	Height int
	Width  int
}

type T3 struct {
	Name  string `rules:"alias:name;required"`
	Age   int
	level int
	T1
}

type t4[T any] struct {
	Name      string
	Age       int
	level     int
	Something T
}

type t5 struct {
	T3
	t2
	Amount  uint64    `rules:"alias:amount;required"`
	Expired time.Time `rules:"alias:expired;required"`
}

func TestGet(t *testing.T) {
	data1 := t5{
		T3: T3{
			Name: "John",
			Age:  45,
			T1:   T1{Title: "engineer", Experience: 2},
		},
		t2: t2{
			Height: 180,
			Width:  80,
		},
		Amount:  777,
		Expired: time.Now(),
	}

	v1, err1 := Get[int](data1, "Age")
	if err1 != nil {
		t.Error(err1)
	}
	if v1 != 45 {
		t.Errorf("got '%v', want '45'", v1)
	}

	_, err2 := Get[any](data1, "Height")
	if err2 == nil {
		t.Error("expected error")
	}

	_, err3 := Get[any](data1, "level")
	if err3 == nil {
		t.Error("expected error")
	}

	v2, err4 := Get[string](data1, "Title")
	if err4 != nil {
		t.Error(err4)
	}
	if v2 != "engineer" {
		t.Errorf("got '%v', want 'engineer'", v2)
	}
}

func TestThrough(t *testing.T) {
	fields := make(map[string]reflect.Type)

	err1 := Through(reflect.TypeFor[t5](), func(name string, field reflect.StructField) (bool, error) {
		fields[name] = field.Type
		return name == "Amount", nil
	})

	if err1 != nil {
		t.Error(err1)
	}

	if len(fields) != 5 {
		t.Errorf("got map of %d elements, want map of five elements", len(fields))
	}

	for _, v := range []string{"Name", "Age", "Title", "Experience", "Amount"} {
		if _, ok := fields[v]; !ok {
			t.Errorf("want key presented: %s", v)
		}
	}

	if fields["Name"].Kind() != reflect.String {
		t.Errorf("got '%v', want 'string'", fields["Name"].Kind())
	}

	if fields["Age"].Kind() != reflect.Int {
		t.Errorf("got '%v', want 'int'", fields["Age"].Kind())
	}

	if fields["Title"].Kind() != reflect.String {
		t.Errorf("got '%v', want 'string'", fields["Title"].Kind())
	}

	if fields["Experience"].Kind() != reflect.Float32 {
		t.Errorf("got '%v', want 'float32'", fields["Experience"].Kind())
	}

	if fields["Amount"].Kind() != reflect.Uint64 {
		t.Errorf("got '%v', want 'float32'", fields["Amount"].Kind())
	}
}

func TestTags(t *testing.T) {
	tags, err1 := Tags(reflect.TypeFor[t5](), "rules")
	if err1 != nil {
		t.Error(err1)
	}

	if len(tags) != 4 {
		t.Errorf("got map of %d elements, want map of four elements", len(tags))
	}

	for _, v := range []string{"Name", "Title", "Amount", "Expired"} {
		if _, ok := tags[v]; !ok {
			t.Errorf("want key presented: %s", v)
		}

		if len(tags[v]) != 2 {
			t.Errorf("got map of %d elements, want map of two elements", len(tags[v]))
		}

		for _, tag := range tags[v] {
			if tag.Key != "alias" && tag.Key != "required" {
				t.Errorf("got tag key '%s', want 'alias' or 'required'", tag.Key)
			}

			if !slices.Contains([]string{v, "name", "title", "amount", "expired", ""}, tag.Value) {
				t.Errorf("got tag value '%s', want one of following: 'name', 'title', 'amount', or empty", tag.Value)
			}
		}
	}
}

func TestTypeOf(t *testing.T) {
	r1, err1 := TypeOf(reflect.TypeFor[t5](), "Age")
	if err1 != nil {
		t.Error(err1)
	}
	if r1.Kind() != reflect.Int {
		t.Errorf("got '%v', want 'int'", r1.Kind())
	}

	r2, err2 := TypeOf(reflect.TypeFor[t5](), "Expired")
	if err2 != nil {
		t.Error(err2)
	}
	if r2.Kind() != reflect.Struct {
		t.Errorf("got '%v', want 'struct'", r2.Kind())
	}

	r3, err3 := TypeOf(reflect.TypeFor[t5](), "Experience")
	if err3 != nil {
		t.Error(err3)
	}
	if r3.Kind() != reflect.Float32 {
		t.Errorf("got '%v', want 'float32'", r3.Kind())
	}
}

func TestCastable(t *testing.T) {
	v1 := [3]string{"a", "b", "c"}
	v2 := v1[1:2]
	v3 := map[string]int{"a": 1, "b": 2, "c": 3}

	v4 := struct {
		Name string
		Age  int
	}{Name: "alex", Age: 18}

	v5 := "test string"
	v6 := &v5

	if !Castable(reflect.TypeOf(v1), reflect.Array) {
		t.Errorf("got false, want true")
	}
	if Castable(reflect.TypeOf(v1), reflect.Struct) {
		t.Errorf("got true, want false")
	}

	if !Castable(reflect.TypeOf(v2), reflect.Slice) {
		t.Errorf("got true, want false")
	}
	if Castable(reflect.TypeOf(v2), reflect.Array) {
		t.Errorf("got true, want false")
	}

	if !Castable(reflect.TypeOf(v3), reflect.Map) {
		t.Errorf("got false, want true")
	}
	if Castable(reflect.TypeOf(v3), reflect.Array) {
		t.Errorf("got true, want false")
	}

	if !Castable(reflect.TypeOf(v4), reflect.Struct) {
		t.Errorf("got false, want true")
	}
	if Castable(reflect.TypeOf(v4), reflect.Array) {
		t.Errorf("got true, want false")
	}

	if !Castable(reflect.TypeOf(v5), reflect.String) {
		t.Errorf("got false, want true")
	}
	if Castable(reflect.TypeOf(v5), reflect.Int) {
		t.Errorf("got true, want false")
	}

	if !Castable(reflect.TypeOf(v6), reflect.String) {
		t.Errorf("got false, want true")
	}
	if Castable(reflect.TypeOf(v6), reflect.Int) {
		t.Errorf("got true, want false")
	}
}

func TestIterate(t *testing.T) {
	v1 := [8]string{"a", "b", "c", "d", "f", "g", "h"}

	err1 := Iterate(v1, func(v interface{}, index int) error {
		if v != v1[index] {
			t.Errorf("got '%v', want '%v'", v, v1[index])
		}

		return nil
	})

	if err1 != nil {
		t.Error(err1)
	}
}
