package auth

import (
	"fmt"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// BenchmarkBcryptCost measures one hash per bcrypt cost, to choose BcryptCost.
// Run on a slow machine:  go test -run XXX -bench BcryptCost ./internal/auth/
func BenchmarkBcryptCost(b *testing.B) {
	pw := []byte("correct horse battery staple")
	for _, cost := range []int{10, 11, 12, 13} {
		b.Run(fmt.Sprintf("cost=%d", cost), func(b *testing.B) {
			for b.Loop() {
				if _, err := bcrypt.GenerateFromPassword(pw, cost); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
