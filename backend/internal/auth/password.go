package auth

import (
	"math"
	"strconv"
	"strings"
)

const passwordDivisor = 1.13535352

func truncate(num float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Trunc(num*factor) / factor
}

// HashPassword aplica o algoritmo senhaCriptografada do ERP.
func HashPassword(password string) string {
	var code float64
	for _, r := range password {
		ascii := float64(r)
		aux := truncate(ascii/passwordDivisor, 8)
		code = truncate(code+aux, 8)
	}
	return strconv.FormatFloat(code, 'f', -1, 64)
}

// CompareHashedPassword compara a senha digitada com o hash numérico armazenado em SUSR.PWD.
func CompareHashedPassword(plain, stored string) bool {
	hashed := HashPassword(plain)
	digitada := truncate(parseFloat(hashed), 7)
	banco := truncate(parseFloat(strings.ReplaceAll(stored, ",", ".")), 7)
	return digitada == banco
}

func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}

func numPwdBD(password string) float64 {
	var shift int
	var value float64
	for i := 0; i < len(password); i++ {
		nch := int(password[i])
		value = math.Pow(float64(nch), 3) * float64(shift)
		shift = (shift + 13) % 23
	}
	return value
}

func clearPwdBD(password string) string {
	chars := "[]{}(),;?*! "
	result := password
	for _, c := range chars {
		result = strings.ReplaceAll(result, string(c), "")
	}
	return result
}

func deCriptPwdBD(password string, keyPass float64) string {
	const (
		minASC = 32
		maxASC = 126
		numPWD = 9753
		numASC = maxASC - minASC + 1
	)

	password = strings.TrimRight(password, " \t")

	offset := keyPass
	if offset <= 1000 {
		offset = numPwdBD(strconv.Itoa(numPWD))
	}

	var b strings.Builder
	for i := 1; i <= len(password); i++ {
		ich := int(password[i-1])
		if ich == 134 {
			ich = 32
		}
		if ich >= minASC && ich <= maxASC {
			ich -= minASC
			nTemp := int(math.Floor(float64(numASC+1) * (offset + 1.5*float64(i))))
			ich = (ich - nTemp) % numASC
			if ich < 0 {
				ich += numASC
			}
		}
		ich += minASC
		b.WriteByte(byte(ich))
	}
	return b.String()
}

// DecryptDBPassword descriptografa o valor de SUSR.PWD.
func DecryptDBPassword(encrypted string) string {
	return strings.ToLower(strings.TrimSpace(clearPwdBD(deCriptPwdBD(strings.TrimSpace(encrypted), 0))))
}

// CompareDecryptedPassword descriptografa PWD e compara com a senha digitada.
func CompareDecryptedPassword(plain, storedEncrypted string) bool {
	decrypted := DecryptDBPassword(storedEncrypted)
	return strings.ToLower(strings.TrimSpace(plain)) == decrypted
}

// VerifyPassword valida a senha usando hash numérico ou descriptografia do ERP.
func VerifyPassword(plain, stored string) bool {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return false
	}
	if CompareHashedPassword(plain, stored) {
		return true
	}
	return CompareDecryptedPassword(plain, stored)
}
