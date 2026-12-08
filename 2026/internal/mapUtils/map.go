package mapUtils

import "cmp"

func MaxKey[K comparable, V cmp.Ordered](m map[K]V) (K, bool) {
	var bestKey K
	var bestVal V

	found := false
	for k, v := range m {
		if !found || v > bestVal {
			bestKey, bestVal, found = k, v, true
		}
	}

	return bestKey, found
}

func MinKey[K comparable, V cmp.Ordered](m map[K]V) (K, bool) {
	var minKey K
	var minVal V

	found := false
	for k, v := range m {
		if !found || v <= minVal {
			minKey, minVal, found = k, v, true
		}
	}

	return minKey, found
}
