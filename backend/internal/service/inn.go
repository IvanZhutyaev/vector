package service

import "strings"

// ValidateINN проверяет ИНН по контрольным суммам ФНС:
// 10 цифр — юридическое лицо, 12 цифр — физлицо/ИП/самозанятый.
func ValidateINN(inn string) bool {
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, inn)
	if len(digits) != 10 && len(digits) != 12 {
		return false
	}
	n := make([]int, len(digits))
	for i, c := range digits {
		n[i] = int(c - '0')
	}
	checksum := func(coeffs []int, count int) int {
		sum := 0
		for i := 0; i < count; i++ {
			sum += n[i] * coeffs[i]
		}
		return (sum % 11) % 10
	}
	if len(n) == 10 {
		return checksum([]int{2, 4, 10, 3, 5, 9, 4, 6, 8}, 9) == n[9]
	}
	return checksum([]int{7, 2, 4, 10, 3, 5, 9, 4, 6, 8}, 10) == n[10] &&
		checksum([]int{3, 7, 2, 4, 10, 3, 5, 9, 4, 6, 8}, 11) == n[11]
}

// NormalizeINN оставляет только цифры ИНН.
func NormalizeINN(inn string) string {
	return strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, inn)
}
