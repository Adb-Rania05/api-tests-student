package utils

// RemoveString возвращает срез без всех вхождений target.
// Используется сьютами, чтобы снять объект с учёта в cleanup, когда тест удалил его сам.
func RemoveString(items []string, target string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item == target {
			continue
		}
		result = append(result, item)
	}
	return result
}
