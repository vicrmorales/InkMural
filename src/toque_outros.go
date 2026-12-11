//go:build !linux

package main

// Fora do Kindle o programa só gera a prévia (-imagem), sem toque.
func (p *painel) ouvirToque(chan<- gesto) {}
