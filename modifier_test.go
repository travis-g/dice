package dice

import (
	"context"
	"encoding/json"
	"testing"
)

var _ = Modifier(&RerollModifier{})
var _ = Modifier(&DropKeepModifier{})
var _ = Modifier(&ExplodeModifier{})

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
		m    interface{}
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
