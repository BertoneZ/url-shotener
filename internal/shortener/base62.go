package shortener

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(alphabet))

// Encode convierte un número entero único en un código corto Base62 (ej: 100001 -> "q0V").
func Encode(num uint64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	var encoded []byte
	for num > 0 {
		remainder := num % base
		encoded = append(encoded, alphabet[remainder])
		num /= base
	}

	// Invertimos el slice para obtener el orden correcto de dígitos
	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded)
}
