package krtcollections

import (
	"slices"
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/kgateway-dev/kgateway/v2/pkg/pluginsdk/ir"
)

type timedPolicyIR struct{ created time.Time }

func (p timedPolicyIR) CreationTime() time.Time { return p.created }
func (p timedPolicyIR) Equals(_ any) bool       { return false }

// A higher-weight policy must sort before a lower-weight policy of the same
// kind, even when a policy of another kind sits between them by creation time.
func TestComparePolicyAttsWeightWithOtherKinds(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	kindA := schema.GroupKind{Group: "a.example.com", Kind: "PolicyA"}
	kindB := schema.GroupKind{Group: "b.example.com", Kind: "PolicyB"}
	att := func(gk schema.GroupKind, name string, weight int32, created time.Time) ir.PolicyAtt {
		return ir.PolicyAtt{
			GroupKind:        gk,
			PolicyIr:         timedPolicyIR{created: created},
			PolicyRef:        &ir.AttachedPolicyRef{Group: gk.Group, Kind: gk.Kind, Namespace: "default", Name: name},
			PrecedenceWeight: weight,
		}
	}
	high := att(kindA, "high", 10, base.Add(2*time.Second))
	low := att(kindA, "low", 0, base)
	other := att(kindB, "other", 0, base.Add(time.Second))

	// Every input order must give the same result.
	inputs := [][]ir.PolicyAtt{
		{other, low, high},
		{other, high, low},
		{low, other, high},
		{low, high, other},
		{high, other, low},
		{high, low, other},
	}
	for _, in := range inputs {
		got := slices.Clone(in)
		slices.SortStableFunc(got, comparePolicyAtts)
		var kindAOrder []string
		for _, p := range got {
			if p.GroupKind == kindA {
				kindAOrder = append(kindAOrder, p.PolicyRef.Name)
			}
		}
		if !slices.Equal(kindAOrder, []string{"high", "low"}) {
			t.Errorf("input %v: got %s order %v, want [high low]", names(in), kindA.Kind, kindAOrder)
		}
	}
}

func names(in []ir.PolicyAtt) []string {
	out := make([]string, 0, len(in))
	for _, p := range in {
		out = append(out, p.PolicyRef.Name)
	}
	return out
}
