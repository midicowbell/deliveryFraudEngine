package hasher

import "strings"

type Normalizer struct{}

func NewNormalizer() *Normalizer {
	return &Normalizer{}
}

func (n *Normalizer) NormalizePhone(userPhone string) string {
	var sb strings.Builder
	sb.Grow(11)

	for i := 0; i < len(userPhone); i++ {
		b := userPhone[i]
		if b >= '1' && b <= '9' {
			sb.WriteByte(b)
		}
	}

	digits := sb.String()

	if len(digits) == 11 && digits[0] == '8' {
		return "7" + digits[1:]
	}

	if len(digits) == 10 {
		return "7" + digits[1:]
	}

	return digits
}
