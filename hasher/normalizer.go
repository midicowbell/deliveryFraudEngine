package hasher

import (
	"strings"

	"antifraud/domain"
)

type Normalizer struct{}

func NewNormalizer() *Normalizer {
	return &Normalizer{}
}

func (n *Normalizer) NormalizeOrder(order *domain.Order) {
	order.UserNumber = n.NormalizePhone(order.UserNumber)
	order.CardToken = n.NormalizeHash(order.CardToken)
	order.DeviceFingerprint = n.NormalizeHash(order.DeviceFingerprint)
	order.BuildingHash = n.NormalizeHash(order.BuildingHash)
}

func (n *Normalizer) NormalizePhone(userPhone string) string {
	var sb strings.Builder
	sb.Grow(11)

	for i := 0; i < len(userPhone); i++ {
		b := userPhone[i]
		if b >= '0' && b <= '9' {
			sb.WriteByte(b)
		}
	}

	digits := sb.String()

	if len(digits) == 11 && digits[0] == '8' {
		return "7" + digits[1:]
	}

	if len(digits) == 10 {
		return "7" + digits
	}

	return digits
}

func (n *Normalizer) NormalizeHash(hash string) string {
	return strings.ToLower(strings.TrimSpace(hash))
}
