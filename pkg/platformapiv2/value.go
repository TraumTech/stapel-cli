package platformapiv2

// Value разыменовывает поле ответа: контракт v2 объявляет все поля сообщений
// необязательными, хотя платформа присылает их всегда.
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
