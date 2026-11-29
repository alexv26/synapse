package main

func contains[K comparable, V any](m map[K]V, key K) bool {
	_, exists := m[key]
	return exists
}

func seeIfInMap[K comparable](m map[K]bool, key K) bool {
	if !contains(m, key) {
		return false
	}

	return m[key]
}
