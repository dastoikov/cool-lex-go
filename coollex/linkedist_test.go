// Copyright 2025-2026 The Cool-lex-Go Contributors, see the CONTRIBUTORS file.
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may not use this file
// except in compliance with the License. You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software distributed under the
// License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing permissions and
// limitations under the License.
package coollex

import (
	"slices"
	"testing"
)

func BenchmarkLinkedList(b *testing.B) {
	for n := 0; n < b.N; n++ {
		list, _ := NewLinkedList(benchAlgorithmN, benchAlgorithmK)
		for list.hasNext() {
			list.next()
		}
	}
}

// Number of nodes for benchmarking newLinkedList.
// That is, the number of elements to choose from, or n.
const (
	benchmarkNewLinkedListHigh   = uint(360_000_000) //
	benchmarkNewLinkedListMedium = uint(780_000)
	benchmarkNewLinkedListLow    = uint(90)
)

// benchmarkNewLinkedList benchmarks the construction of a list with `n` nodes
func benchmarkNewLinkedList(b *testing.B, n uint) {
	for i := 0; i < b.N; i++ {
		_ = newLinkedList(n/2, n/2)
	}
}

func BenchmarkNewLinkedListLow(b *testing.B) {
	benchmarkNewLinkedList(b, benchmarkNewLinkedListLow)
}

func BenchmarkNewLinkedListMedium(b *testing.B) {
	benchmarkNewLinkedList(b, benchmarkNewLinkedListMedium)
}

func BenchmarkNewLinkedListHigh(b *testing.B) {
	benchmarkNewLinkedList(b, benchmarkNewLinkedListHigh)
}

func TestValueTrueNodes(t *testing.T) {
	testCases := []struct {
		input  []bool // blueprint for the linked list
		expect []uint // indices of value-true nodes
	}{
		{[]bool{true}, []uint{0}},
		{[]bool{false}, []uint{}},
		{[]bool{false, false}, []uint{}},
		{[]bool{false, true}, []uint{1}},
		{[]bool{true, false}, []uint{0}},
		{[]bool{true, true}, []uint{0, 1}},
		{[]bool{false, true, false}, []uint{1}},
	}

	// construct a linked list from the given values
	newLinkedList := func(values []bool) *node {
		if len(values) == 0 {
			return nil
		}
		nodes := make([]node, len(values))
		nodes[0].value = values[0]
		for i := 1; i < len(values); i++ {
			nodes[i].value = values[i]
			nodes[i-1].next = &nodes[i]
		}
		return &nodes[0]
	}

	// testing function
	test := func(head *node) []uint {
		actual := make([]uint, 0)
		for elem := range head.valueTrueNodes() {
			actual = append(actual, elem)
		}
		return actual
	}

	// test exec
	for _, tc := range testCases {
		linkedList := newLinkedList(tc.input)
		actual := test(linkedList)
		slices.Sort(tc.expect)
		slices.Sort(actual)
		if !slices.Equal(tc.expect, actual) {
			t.Fatalf("expected %v, got %v, for values %v", tc.expect, actual, tc.input)
		}
	}
}

func TestLinkedList(t *testing.T) {
	testCoollex(t, construct(NewLinkedList))
}
