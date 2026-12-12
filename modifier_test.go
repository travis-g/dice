package dice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

var (
	_ Modifier = (*RerollModifier)(nil)
	_ Modifier = (*DropKeepModifier)(nil)
	_ Modifier = (*ExplodeModifier)(nil)
	_ Modifier = (*SortModifier)(nil)
	_ Modifier = (*CriticalSuccessModifier)(nil)
	_ Modifier = (*CriticalFailureModifier)(nil)
)

// Ensure modifiers and their supporting types implement fmt.Stringer.
var (
	_ fmt.Stringer = (*RerollModifier)(nil)
	_ fmt.Stringer = (*DropKeepModifier)(nil)
	_ fmt.Stringer = (*ExplodeModifier)(nil)
	_ fmt.Stringer = (*SortModifier)(nil)
	_ fmt.Stringer = (*CriticalSuccessModifier)(nil)
	_ fmt.Stringer = (*CriticalFailureModifier)(nil)
	_ fmt.Stringer = (ModifierList)(nil)
	_ fmt.Stringer = CompareOp(0)
)

func TestExplodeModifier_Valid(t *testing.T) {
	tests := []struct {
		name string
		m    *ExplodeModifier
		die  *Die
		want bool
	}{
		{"default target max face", &ExplodeModifier{CompareTarget: &CompareTarget{}}, &Die{Size: 6, Result: NewResult(6)}, true},
		{"default target below max face", &ExplodeModifier{CompareTarget: &CompareTarget{}}, &Die{Size: 6, Result: NewResult(5)}, false},
		{"explicit equal target", &ExplodeModifier{CompareTarget: &CompareTarget{Target: 6}}, &Die{Size: 6, Result: NewResult(6)}, true},
		{"explicit equal target mismatch", &ExplodeModifier{CompareTarget: &CompareTarget{Target: 6}}, &Die{Size: 6, Result: NewResult(1)}, false},
		{"less than", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: LSS, Target: 3}}, &Die{Size: 6, Result: NewResult(2)}, true},
		{"less than mismatch", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: LSS, Target: 3}}, &Die{Size: 6, Result: NewResult(3)}, false},
		{"less than or equal", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: LEQ, Target: 3}}, &Die{Size: 6, Result: NewResult(3)}, true},
		{"greater than", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: GTR, Target: 4}}, &Die{Size: 6, Result: NewResult(5)}, true},
		{"greater than mismatch", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: GTR, Target: 4}}, &Die{Size: 6, Result: NewResult(4)}, false},
		{"greater than or equal", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: GEQ, Target: 5}}, &Die{Size: 6, Result: NewResult(5)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.Valid(context.Background(), tt.die)
			if err != nil {
				t.Fatalf("ExplodeModifier.Valid() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("ExplodeModifier.Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModifier_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		m    Modifier
		want string
	}{
		{"reroll", &RerollModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 1}}, "reroll"},
		{"explode", &ExplodeModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 6}}, "explode"},
		{"dropkeep", &DropKeepModifier{Method: DropKeepMethodDropLowest, Num: 1}, "dropkeep"},
		{"sort", &SortModifier{Direction: SortDirectionAscending}, "sort"},
		{"critical success", &CriticalSuccessModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 20}}, "critical_success"},
		{"critical failure", &CriticalFailureModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 1}}, "critical_failure"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.m)
			if err != nil {
				t.Fatalf("json.Marshal(%T) error = %v", tt.m, err)
			}
			got := make(map[string]interface{})
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", data, err)
			}
			if got["type"] != tt.want {
				t.Errorf("%T type = %v, want %v", tt.m, got["type"], tt.want)
			}
		})
	}
}

func TestModifierList_UnmarshalJSON(t *testing.T) {
	want := ModifierList{
		&RerollModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 1}, Once: true},
		&ExplodeModifier{CompareTarget: &CompareTarget{Compare: GEQ, Target: 6}, Once: true},
		&DropKeepModifier{Method: DropKeepMethodDropLowest, Num: 2},
		&SortModifier{Direction: SortDirectionDescending},
		&CriticalSuccessModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 20}},
		&CriticalFailureModifier{CompareTarget: &CompareTarget{Compare: EQL, Target: 1}},
	}
	tests := []struct {
		name string
		data []byte
		want ModifierList
	}{
		{"round trip", nil, want},
		{
			"explicit",
			[]byte(`[{"type":"reroll","compare":"=","target":1,"once":true},{"type":"explode","compare":">=","target":6,"once":true},{"type":"dropkeep","op":"dl","num":2},{"type":"sort","direction":1},{"type":"critical_success","compare":"=","target":20},{"type":"critical_failure","compare":"=","target":1}]`),
			want,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.data == nil {
				var err error
				if tt.data, err = json.Marshal(want); err != nil {
					t.Fatalf("json.Marshal(ModifierList) error = %v", err)
				}
			}
			var got ModifierList
			if err := json.Unmarshal(tt.data, &got); err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", tt.data, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ModifierList.UnmarshalJSON(%s) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestModifierList_UnmarshalJSON_Errors(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"unknown type", `[{"type":"unknown"}]`},
		{"missing type", `[{"target":1}]`},
		{"not a list", `{"type":"reroll"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m ModifierList
			if err := json.Unmarshal([]byte(tt.data), &m); err == nil {
				t.Errorf("json.Unmarshal(%s) error = nil, want error", tt.data)
			}
		})
	}
}

func TestCompareOp_UnmarshalJSON(t *testing.T) {
	type args struct {
		data []byte
	}
	var c CompareOp
	tests := []struct {
		name    string
		c       *CompareOp
		args    args
		wantErr bool
	}{
		{"encoded", &c, args{
			[]byte(`"\u003c"`),
		}, false},
		{"unencoded", &c, args{
			[]byte(`"<"`),
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.c.UnmarshalJSON(tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("CompareOp.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestModifierErrors(t *testing.T) {
	ctx := context.Background()
	nonGroup := &Die{Size: 6}
	tests := []struct {
		name string
		got  error
		want error
	}{
		{"reroll apply nil", (*RerollModifier)(nil).Apply(ctx, nonGroup), ErrNilModifier},
		{"critical success apply nil", (*CriticalSuccessModifier)(nil).Apply(ctx, nonGroup), ErrNilModifier},
		{"critical failure apply nil", (*CriticalFailureModifier)(nil).Apply(ctx, nonGroup), ErrNilModifier},
		{"dropkeep wrong target", (&DropKeepModifier{}).Apply(ctx, nonGroup), ErrNotDiceGroup},
		{"sort wrong target", (&SortModifier{}).Apply(ctx, nonGroup), ErrNotDiceGroup},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.got, tt.want) {
				t.Errorf("error = %v, want %v", tt.got, tt.want)
			}
		})
	}
}
