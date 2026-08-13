package diff

import (
	"reflect"
	"testing"
)

func TestCompareEqual(t *testing.T) {
	result := Compare(
		map[string]string{"A": "1", "B": "2"},
		map[string]string{"B": "2", "A": "1"},
	)
	if len(result.Changed) != 0 || len(result.OnlyInFirst) != 0 || len(result.OnlyInSecond) != 0 {
		t.Fatalf("expected no differences, got %+v", result)
	}
}

func TestCompareChanged(t *testing.T) {
	result := Compare(
		map[string]string{"A": "1", "B": "2"},
		map[string]string{"A": "9", "B": "2"},
	)
	if len(result.Changed) != 1 {
		t.Fatalf("expected 1 changed key, got %+v", result)
	}
	values, ok := result.Changed["A"]
	if !ok {
		t.Fatal("expected key A in changed")
	}
	if values != [2]string{"1", "9"} {
		t.Errorf("got %v, want [1 9]", values)
	}
}

func TestCompareOnlyInFirst(t *testing.T) {
	result := Compare(
		map[string]string{"A": "1", "B": "2"},
		map[string]string{"B": "2"},
	)
	if !reflect.DeepEqual(result.OnlyInFirst, []string{"A"}) {
		t.Errorf("got %v, want [A]", result.OnlyInFirst)
	}
	if len(result.OnlyInSecond) != 0 || len(result.Changed) != 0 {
		t.Errorf("unexpected extra differences: %+v", result)
	}
}

func TestCompareOnlyInSecond(t *testing.T) {
	result := Compare(
		map[string]string{"B": "2"},
		map[string]string{"A": "1", "B": "2"},
	)
	if !reflect.DeepEqual(result.OnlyInSecond, []string{"A"}) {
		t.Errorf("got %v, want [A]", result.OnlyInSecond)
	}
	if len(result.OnlyInFirst) != 0 || len(result.Changed) != 0 {
		t.Errorf("unexpected extra differences: %+v", result)
	}
}

func TestCompareEmptyMaps(t *testing.T) {
	result := Compare(map[string]string{}, map[string]string{})
	if len(result.Changed) != 0 || len(result.OnlyInFirst) != 0 || len(result.OnlyInSecond) != 0 {
		t.Fatalf("expected no differences, got %+v", result)
	}
}
