package utils

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GenerateLuhnCardNumber(prefix string) string {
	base := prefix
	for len(base) < 15 {
		base += fmt.Sprintf("%d", rand.Intn(10))
	}
	check := luhnCheckDigit(base)
	return base + fmt.Sprintf("%d", check)
}

func ValidateLuhn(number string) bool {
	sum := 0
	alt := false
	for i := len(number) - 1; i >= 0; i-- {
		n := int(number[i] - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

func luhnCheckDigit(number string) int {
	sum := 0
	alt := true
	for i := len(number) - 1; i >= 0; i-- {
		n := int(number[i] - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return (10 - (sum % 10)) % 10
}

func AnnuityPayment(principal float64, annualRate float64, months int) float64 {
	if months <= 0 {
		return 0
	}
	monthlyRate := annualRate / 12.0 / 100.0
	if monthlyRate == 0 {
		return principal / float64(months)
	}
	pow := math.Pow(1+monthlyRate, float64(months))
	return principal * ((monthlyRate * pow) / (pow - 1))
}
