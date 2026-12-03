// join_test.go
package mygotools

import "testing"

func TestOneElements(t *testing.T) {
	// t.Error("no test written yet")
	list := []string{"apple"}
	result := JoinWithCommas(list)
	if result != "apple" {
		t.Errorf("JoinWithCommas(%q) = %q; want \"apple\"", list, result)
		// t.Error("did not get expected result")
	}
}

func TestTwoElements(t *testing.T) {
	// t.Error("no test written yet")
	list := []string{"apple", "orange"}
	result := JoinWithCommas(list)
	if result != "apple and orange" {
		t.Errorf("JoinWithCommas(%q) = %q; want \"apple and orange\"", list, result)
		// t.Error("did not get expected result")
	}
}

func TestThreeElements(t *testing.T) {
	// t.Error("no test here either")
	list := []string{"apple", "orange", "banana"}
	result := JoinWithCommas(list)
	if result != "apple, orange, and banana" {
		t.Errorf("JoinWithCommas(%q) = %q; want \"apple, orange, and banana\"", list, result)
		// t.Error("did not get expected result")
	}
}
