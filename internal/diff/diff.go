package diff

type DiffResult struct {
	Changed      map[string][2]string
	OnlyInFirst  []string
	OnlyInSecond []string
}

func Compare(first, second map[string]string) DiffResult {
	result := DiffResult{
		Changed: make(map[string][2]string),
	}

	for key, firstValue := range first {
		if secondValue, exists := second[key]; exists {
			if firstValue != secondValue {
				result.Changed[key] = [2]string{firstValue, secondValue}
			}
		} else {
			result.OnlyInFirst = append(result.OnlyInFirst, key)
		}
	}

	for key := range second {
		if _, exists := first[key]; !exists {
			result.OnlyInSecond = append(result.OnlyInSecond, key)
		}
	}

	return result
}
