package shortener

import (
	"errors"
	"net/url"
	"strings"
)

var (
	ErrInvalidAlias  = errors.New("el alias personalizado debe tener entre 2 y 40 caracteres (letras, números o guiones)")
	ErrReservedAlias = errors.New("ese alias está reservado por el sistema")
)

var reservedWords = map[string]bool{
	"api":         true,
	"swagger":     true,
	"docs":        true,
	"health":      true,
	"static":      true,
	"assets":      true,
	"favicon.ico": true,
}

var ignoredSegments = map[string]bool{
	"www": true, "http": true, "https": true, "com": true, "org": true,
	"net": true, "ar": true, "es": true, "io": true, "app": true,
	"index": true, "home": true, "html": true, "htm": true, "php": true,
	"watch": true, "view": true, "item": true, "product": true, "productos": true,
	"producto": true, "categoria": true, "category": true, "article": true,
	"articulo": true, "post": true, "posts": true, "blog": true, "pages": true,
	"page": true, "es-ar": true, "en-us": true,
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
	"ä", "a", "ë", "e", "ï", "i", "ö", "o", "ü", "u",
	"ñ", "n",
)

// SanitizeAlias limpia y valida un alias escrito manualmente por el usuario (ej: "Mis Macetas!" -> "mis-macetas").
func SanitizeAlias(raw string) (string, error) {
	slug := slugify(raw)
	if len(slug) < 2 || len(slug) > 40 {
		return "", ErrInvalidAlias
	}
	if reservedWords[slug] {
		return "", ErrReservedAlias
	}
	return slug, nil
}

// BuildSmartCode genera un código corto legible combinando una palabra clave de la URL con el ID Base62 único.
// Ejemplo: ("https://vivero.com/tienda/macetas-de-barro", 100001) -> "macetas-q0V".
func BuildSmartCode(rawURL string, seqID uint64) string {
	shortID := Encode(seqID)
	keyword := extractKeyword(rawURL)
	if keyword == "" {
		return shortID
	}
	return keyword + "-" + shortID
}

// extractKeyword obtiene una palabra representativa de la ruta de la URL (o del dominio si no hay ruta útil).
func extractKeyword(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	// 1. Buscamos primero en los segmentos del path (de atrás hacia adelante suele estar el tema específico)
	segments := strings.Split(parsed.Path, "/")
	for i := len(segments) - 1; i >= 0; i-- {
		seg := segments[i]
		// Quitamos extensiones comunes como .html
		if dot := strings.LastIndexByte(seg, '.'); dot > 0 {
			seg = seg[:dot]
		}
		words := strings.Split(slugify(seg), "-")
		for _, w := range words {
			if isDescriptiveWord(w) {
				return truncate(w, 15)
			}
		}
	}

	// 2. Si la URL no tiene path descriptivo (ej: https://www.google.com), usamos el nombre del dominio
	hostParts := strings.Split(strings.ToLower(parsed.Hostname()), ".")
	for _, part := range hostParts {
		clean := slugify(part)
		if isDescriptiveWord(clean) {
			return truncate(clean, 15)
		}
	}

	return ""
}

func isDescriptiveWord(w string) bool {
	if len(w) < 3 || ignoredSegments[w] || reservedWords[w] {
		return false
	}
	// Descartamos cadenas que sean solo números (ej: IDs "12345" en una URL)
	hasLetter := false
	for i := 0; i < len(w); i++ {
		if w[i] >= 'a' && w[i] <= 'z' {
			hasLetter = true
			break
		}
	}
	return hasLetter
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = accentReplacer.Replace(s)

	var b strings.Builder
	lastDash := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		if isAlphaNum {
			b.WriteByte(c)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}

	return strings.Trim(b.String(), "-")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
