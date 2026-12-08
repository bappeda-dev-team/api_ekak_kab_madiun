package helper

import (
	"fmt"
)

func RequiredJenisTargets(jenisTarget string) ([]string, error) {
	switch jenisTarget {
	case "renstra":
		return []string{}, nil
	case "ranwal":
		return []string{"ranwal"}, nil
	case "rankhir":
		return []string{"ranwal", "rankhir"}, nil
	case "penetapan":
		return []string{"rankhir", "penetapan"}, nil
	default:
		return nil, fmt.Errorf(
			"jenis target tidak dikenali: %s", jenisTarget,
		)
	}
}
