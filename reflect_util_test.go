package gormx

import (
	"reflect"
	"testing"
)

func TestInterface2Array(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want []any
	}{
		{name: "nil", in: nil, want: nil},
		{name: "single", in: "x", want: []any{"x"}},
		{name: "slice", in: []int{1, 2}, want: []any{1, 2}},
		{name: "array", in: [2]string{"a", "b"}, want: []any{"a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Interface2Array(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Interface2Array(%v) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestCamel2Snake(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"UserID":     "user_i_d",
		"CreateAt":   "create_at",
		"create_at":  "create_at",
		"HTTPServer": "h_t_t_p_server",
	}

	for in, want := range tests {
		if got := Camel2Snake(in); got != want {
			t.Fatalf("Camel2Snake(%q) = %q, want %q", in, got, want)
		}
	}
}
